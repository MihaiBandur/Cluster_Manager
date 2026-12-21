import asyncio

import grpc
import sonora.wsgi
from hypercorn.asyncio import serve as hypercorn_serve
from hypercorn.config import Config

import auth_pb2_grpc

CORS_REQUEST_HEADERS = "Content-Type, Grpc-Timeout, X-Grpc-Web, X-User-Agent"
CORS_EXPOSED_HEADERS = "Grpc-Status, Grpc-Message, Grpc-Status-Details-Bin"
CORS_MAX_AGE = "600"

class _Context:
    def __init__(self, context):
        self._context = context

    def abort(self, code, details):
        self._context.abort(code, details)

    def code(self):
        code = self._context.code
        return None if code == grpc.StatusCode.OK else code

    def details(self):
        return (self._context.details or "").encode()


class _Servicer:
    def __init__(self, servicer):
        self._servicer = servicer

    def __getattr__(self, name):
        method = getattr(self._servicer, name)
        return lambda request, context: method(request, _Context(context))
        


def cors(app, allowed_origins):

    def middleware(environ, start_response):
        origin = environ.get("HTTP_ORIGIN")
        if not origin:
            return app(environ, start_response)

        headers = [("Vary", "Origin")]
        if origin in allowed_origins:
            headers.append(("Access-Control-Allow-Origin", origin))
            is_preflight = (environ["REQUEST_METHOD"] == "OPTIONS"
                            and "HTTP_ACCESS_CONTROL_REQUEST_METHOD" in environ)

            if is_preflight:
                start_response("204 No Content", headers + [
                    ("Vary", "Access-Control-Request-Method"),
                    ("Vary", "Access-Control-Request-Headers"),
                    ("Access-Control-Allow-Methods", "POST"),
                    ("Access-Control-Allow-Headers", CORS_REQUEST_HEADERS),
                    ("Access-Control-Max-Age", CORS_MAX_AGE),
                ])
                return []
            headers.append(("Access-Control-Expose-Headers", CORS_EXPOSED_HEADERS))

        def start_with_cors(status, response_headers, exc_info=None):
            return start_response(status, response_headers + headers, exc_info)

        return app(environ, start_with_cors)

    return middleware

def _sonora_hypercorn(app):
    def wrapper(environ, start_response):
        if environ.get("HTTP_ACCEPT", "*/*") == "*/*" and environ.get("CONTENT_TYPE"):
            environ["HTTP_ACCEPT"] = environ["CONTENT_TYPE"]
        body = app(environ, start_response)
        return [b""] if body == [] else body

    return wrapper
def create_app(servicer, allowed_origins):
    app =sonora.wsgi.grpcWSGI(enable_cors=False)
    auth_pb2_grpc.add_AuthServicer_to_server(_Servicer(servicer=servicer), server=app)
    return _sonora_hypercorn(cors(app=app, allowed_origins=allowed_origins))

def serve(servicer, address, allowed_origins, certfile=None, keyfile=None):
    config = Config()
    config.bind = [address]
    if certfile:
        config.certfile = certfile
        config.keyfile = keyfile
    asyncio.run(hypercorn_serve(create_app(servicer, allowed_origins), config, mode="wsgi"))



