FROM golang:1.22.2-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/file-analysis ./cmd/file-analysis
COPY internal/fileanalysis ./internal/fileanalysis
COPY internal/httpx ./internal/httpx
RUN CGO_ENABLED=0 go build -o /file-analysis ./cmd/file-analysis

FROM scratch
WORKDIR /app
COPY --from=build /file-analysis /file-analysis
EXPOSE 8082
ENTRYPOINT ["/file-analysis"]
