FROM golang:1.22.2-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/gateway ./cmd/gateway
COPY internal/gateway ./internal/gateway
COPY internal/httpx ./internal/httpx
RUN CGO_ENABLED=0 go build -o /gateway ./cmd/gateway

FROM scratch
WORKDIR /app
COPY --from=build /gateway /gateway
EXPOSE 8080
ENTRYPOINT ["/gateway"]
