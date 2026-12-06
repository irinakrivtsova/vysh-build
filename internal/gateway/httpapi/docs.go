package httpapi

import (
	"embed"
	"net/http"
)

//go:embed docs/index.html docs/swagger-init.js docs/swagger-ui.css docs/swagger-ui-bundle.js docs/favicon.png docs/LICENSE docs/NOTICE docs/swagger-ui-bundle.js.LICENSE.txt
var swaggerUI embed.FS

//go:embed docs/openapi.yaml
var openAPI []byte

func registerDocs(mux *http.ServeMux) {
	mux.Handle("GET /docs/", http.FileServerFS(swaggerUI))
	mux.HandleFunc("GET /docs/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(openAPI)
	})
}
