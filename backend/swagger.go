package main

import (
	_ "embed"
	"net/http"

	"github.com/labstack/echo/v4"
)

// go:embed ใส่เนื้อหาไฟล์ลงตัวแปรตอน compile จึงไม่ต้อง copy ไฟล์ไปกับโปรแกรม
//
//go:embed openapi.yaml
var openAPISpec []byte

// ไฟล์ของ Swagger UI โหลดจาก CDN เครื่องที่เปิดหน้านี้จึงต้องต่ออินเทอร์เน็ต
const swaggerHTML = `<!DOCTYPE html>
<html lang="th">
<head>
  <meta charset="utf-8">
  <title>Parcel Tracker API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({ url: "/swagger/openapi.yaml", dom_id: "#swagger-ui" });
  </script>
</body>
</html>`

func registerSwagger(e *echo.Echo) {
	e.GET("/swagger", func(c echo.Context) error {
		return c.HTML(http.StatusOK, swaggerHTML)
	})
	e.GET("/swagger/openapi.yaml", func(c echo.Context) error {
		return c.Blob(http.StatusOK, "application/yaml", openAPISpec)
	})
}
