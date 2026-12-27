#Serviciul Job-Management laboraotor

#imagina pentru build programului go
FROM golang:1.27.3-alpine AS build

WORKDIR /src



COPY go_services/go.mod go_services/go.sum ./

RUN go mod download

COPY go_services/ .


RUN CGO_ENABLED=0 go build -p 1 -tags nomsgpack -trimpath -ldflags="-s -w" -o /out/job-management-service .

# Etapa  containerul REST din student-kit (rest-service/Dockerfile): executorul + serverul nostru.

#pregatim executorul nostru python 
FROM python:3.12-slim


RUN python3 -m venv /opt/ssh-executor/venv && \
    /opt/ssh-executor/venv/bin/pip install --no-cache-dir asyncssh==2.21.0 pymongo==4.15.1

COPY student-kit/rest-service/ssh-executor/ /opt/ssh-executor/

RUN chmod 0755 /opt/ssh-executor/run-with.sh

#Etapa de executie e programului nostru go job-management
COPY --from=build /out/job-management-service /usr/local/bin/job-management-service

ENV GIN_MODE=release \
    PORT=8080 \
    SCRIPTS_DIR=/var/lib/lab-manager/scripts
EXPOSE 8080


COPY go_services/mongo-uri.sh /usr/local/bin/mongo-uri.sh
RUN chmod 0755 /usr/local/bin/mongo-uri.sh
ENTRYPOINT ["/usr/local/bin/mongo-uri.sh"]
CMD ["/usr/local/bin/job-management-service"]

#comanda de executie pentru programul serviciul nostru job-management
#./usr/local/bin/job-management-service "/opt/ssh-executor/run-with.sh"
