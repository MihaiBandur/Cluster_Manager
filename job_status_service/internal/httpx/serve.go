package httpx

import (
	"net/http"
	"time"
)

func Serve(handler http.Handler, port, certFile, keyFile string) error {
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetHTTP2(true)
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		Protocols:         &protocols,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if certFile == "" {
		return server.ListenAndServe()
	}
	return server.ListenAndServeTLS(certFile, keyFile)
}
