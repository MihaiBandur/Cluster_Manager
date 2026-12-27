#Servicul Job-status laborator 4 

# Etapa 1 compilarea

#Se ia o imagine de go 
FROM golang:1.27.3-alpine AS build

WORKDIR /src

# Dependintele intai: Docker refoloseste acest strat cat timp go.mod si go.sum nu se schimba.
#se copiaza fiserele care detin dependente la noi in proiect 

COPY go_services/go.mod go_services/go.sum ./

RUN go mod download

COPY go_services/ .

#comanda pentru compilarea fisierului pe alpine 
#CGO_ENABLED=0 se foloseste pentru a elimina librariile c din 
#-p 1 se compileaza cate un pachet pe rand 
#-tags nomsgpack gin fara nomsgpack deoarece nu il folosim
#-trimpath
# -ldflags="-s -w" se scot informatiile ptr debugging
# -o /out/job-status unde gasim fisierul executabil 
RUN CGO_ENABLED=0 go build -p 1 -tags nomsgpack -trimpath -ldflags="-s -w" -o /out/job-status ./cmd/job-status

# Etapa 2 luam executabilul static, fara shell, ca utilizator nonroot.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/job-status /job-status
ENV GIN_MODE=release PORT=8081 
EXPOSE 8081
ENTRYPOINT ["/job-status"]
