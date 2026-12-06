# RESTful Job Status Service (L4 2.2, SP 1.4): doar serviciul Go, fara executor.
# Se construieste din radacina proiectului, ca job-management (docker-compose.yml: context "."),
# deci foloseste acelasi .dockerignore.

# Etapa 1: compilarea (imagine mare, folosita doar la build).
FROM golang:1.27.3-alpine AS build
WORKDIR /src
# Dependintele intai: Docker refoloseste acest strat cat timp go.mod si go.sum nu se schimba.
COPY go_services/go.mod go_services/go.sum ./
RUN go mod download
COPY go_services/ .
# nomsgpack: Gin fara suportul MessagePack, pe care nu-l folosim. Asa nu se mai compileaza
# github.com/ugorji/go/codec, pachetul care cere cea mai multa memorie la build.
RUN CGO_ENABLED=0 go build -p 1 -tags nomsgpack -trimpath -ldflags="-s -w" -o /out/job-status ./cmd/job-status

# Etapa 2: doar executabilul static (fara shell, fara manager de pachete), ca utilizator nonroot.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/job-status /job-status
ENV GIN_MODE=release \
    PORT=8081
EXPOSE 8081
ENTRYPOINT ["/job-status"]
