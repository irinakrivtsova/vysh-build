FROM golang:1.22.2-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/file-store ./cmd/file-store
COPY internal/filestore ./internal/filestore
RUN CGO_ENABLED=0 go build -o /file-store ./cmd/file-store

FROM scratch
WORKDIR /app
COPY --from=build /file-store /file-store
EXPOSE 8081
ENTRYPOINT ["/file-store"]
