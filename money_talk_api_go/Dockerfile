# Image de l'API : build Go statique, puis image distroless sans shell, exécutée en non-root.
FROM golang:1.27.3-alpine3.24 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go openapi.yaml ./
COPY auth ./auth
COPY domain ./domain
COPY middleware ./middleware
COPY repository ./repository
COPY transactions ./transactions
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV GIN_MODE=release PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
