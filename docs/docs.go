package docs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.json
var spec []byte

const swaggerHTML = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>Swagger UI</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>
window.onload = function () {
	SwaggerUIBundle({ url: "/swagger/openapi.json", dom_id: "#swagger-ui" });
};
</script>
</body>
</html>`

func OpenAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(spec)
}

func SwaggerUIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(swaggerHTML))
}
