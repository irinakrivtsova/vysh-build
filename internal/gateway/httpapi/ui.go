package httpapi

import (
	"embed"
	"net/http"
)

//go:embed ui
var reportUI embed.FS

func registerReportUI(mux *http.ServeMux) {
	mux.Handle("GET /ui/", http.FileServerFS(reportUI))
}
