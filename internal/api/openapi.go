package api

import "net/http"

const openapiSpec = `{
  "openapi": "3.0.3",
  "info": {
    "title": "МИК-ГОСТ API",
    "description": "REST API панели управления постквантовым криптошлюзом МИК-ГОСТ",
    "version": "1.0.0",
    "contact": { "name": "Кротов Н.А.", "email": "krotov@mephi.ru" }
  },
  "servers": [{ "url": "/api/v1", "description": "Основной API" }],
  "components": {
    "securitySchemes": {
      "bearerAuth": { "type": "http", "scheme": "bearer", "bearerFormat": "JWT" }
    }
  },
  "security": [{ "bearerAuth": [] }],
  "paths": {
    "/auth/login": {
      "post": {
        "tags": ["Auth"],
        "summary": "Аутентификация",
        "security": [],
        "requestBody": { "content": { "application/json": { "schema": { "type": "object", "properties": { "username": { "type": "string" }, "password": { "type": "string" } } } } } },
        "responses": { "200": { "description": "JWT tokens" }, "401": { "description": "Invalid credentials" } }
      }
    },
    "/auth/refresh": { "post": { "tags": ["Auth"], "summary": "Обновить JWT", "responses": { "200": { "description": "New tokens" } } } },
    "/auth/logout": { "delete": { "tags": ["Auth"], "summary": "Выход", "responses": { "200": { "description": "OK" } } } },
    "/auth/totp/setup": { "post": { "tags": ["Auth"], "summary": "Настройка TOTP", "responses": { "200": { "description": "QR code" } } } },
    "/auth/totp/verify": { "post": { "tags": ["Auth"], "summary": "Проверка TOTP", "responses": { "200": { "description": "OK" } } } },
    "/crypto/profiles": { "get": { "tags": ["Crypto"], "summary": "Список KEM-модулей", "responses": { "200": { "description": "Profiles list" } } } },
    "/crypto/profiles/{id}": { "get": { "tags": ["Crypto"], "summary": "Детали KEM-модуля", "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string" } }], "responses": { "200": { "description": "Profile" } } } },
    "/crypto/profiles/{id}/activate": { "post": { "tags": ["Crypto"], "summary": "Активировать KEM (admin, TOTP)", "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string" } }], "responses": { "200": { "description": "OK" } } } },
    "/crypto/benchmark": { "post": { "tags": ["Crypto"], "summary": "Запустить бенчмарк", "responses": { "200": { "description": "Results" } } } },
    "/tunnels": {
      "get": { "tags": ["Tunnels"], "summary": "Список туннелей", "responses": { "200": { "description": "Tunnels" } } },
      "post": { "tags": ["Tunnels"], "summary": "Создать туннель", "responses": { "201": { "description": "Created" } } }
    },
    "/tunnels/{id}": {
      "get": { "tags": ["Tunnels"], "summary": "Детали туннеля", "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string" } }], "responses": { "200": { "description": "Tunnel" } } },
      "delete": { "tags": ["Tunnels"], "summary": "Удалить туннель", "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string" } }], "responses": { "200": { "description": "OK" } } }
    },
    "/certs": { "get": { "tags": ["Certificates"], "summary": "Список сертификатов", "responses": { "200": { "description": "Certs" } } } },
    "/certs/csr": { "post": { "tags": ["Certificates"], "summary": "Генерация CSR", "responses": { "200": { "description": "CSR" } } } },
    "/network/interfaces": { "get": { "tags": ["Network"], "summary": "Сетевые интерфейсы", "responses": { "200": { "description": "Interfaces" } } } },
    "/network/routes": { "get": { "tags": ["Network"], "summary": "Таблица маршрутов", "responses": { "200": { "description": "Routes" } } } },
    "/network/firewall": { "get": { "tags": ["Network"], "summary": "Правила МЭ (nftables)", "responses": { "200": { "description": "Rules" } } } },
    "/security/anomaly": { "get": { "tags": ["Security"], "summary": "NPU Anomaly Detection", "responses": { "200": { "description": "Events" } } } },
    "/security/hwrot": { "get": { "tags": ["Security"], "summary": "HW Root of Trust", "responses": { "200": { "description": "Status" } } } },
    "/logs/audit": { "get": { "tags": ["Logs"], "summary": "Журнал аудита", "responses": { "200": { "description": "Entries" } } } },
    "/monitoring/export": { "get": { "tags": ["Monitoring"], "summary": "Настройки экспорта", "responses": { "200": { "description": "Config" } } } },
    "/users": {
      "get": { "tags": ["Users"], "summary": "Список пользователей (admin)", "responses": { "200": { "description": "Users" } } },
      "post": { "tags": ["Users"], "summary": "Создать пользователя (admin)", "responses": { "201": { "description": "Created" } } }
    },
    "/users/{id}": {
      "put": { "tags": ["Users"], "summary": "Обновить пользователя (admin)", "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string" } }], "responses": { "200": { "description": "OK" } } },
      "delete": { "tags": ["Users"], "summary": "Удалить пользователя (admin)", "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string" } }], "responses": { "200": { "description": "OK" } } }
    },
    "/system/info": { "get": { "tags": ["System"], "summary": "Информация о системе", "responses": { "200": { "description": "Info" } } } },
    "/system/backups": { "get": { "tags": ["System"], "summary": "Список бэкапов", "responses": { "200": { "description": "Backups" } } } },
    "/system/firmware": { "get": { "tags": ["System"], "summary": "Информация о прошивке", "responses": { "200": { "description": "Firmware" } } } },
    "/system/licenses": { "get": { "tags": ["System"], "summary": "Лицензии компонентов", "responses": { "200": { "description": "Licenses" } } } },
    "/system/connections": { "get": { "tags": ["System"], "summary": "Порты и соединения", "responses": { "200": { "description": "Connections" } } } },
    "/system/diagnostics/ping": { "post": { "tags": ["Diagnostics"], "summary": "Ping хоста", "responses": { "200": { "description": "Result" } } } },
    "/system/diagnostics/traceroute": { "post": { "tags": ["Diagnostics"], "summary": "Traceroute", "responses": { "200": { "description": "Result" } } } },
    "/system/diagnostics/dns": { "post": { "tags": ["Diagnostics"], "summary": "DNS Lookup", "responses": { "200": { "description": "Records" } } } }
  }
}`

// Swagger UI HTML (CDN-based, minimal)
const swaggerHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <title>МИК-ГОСТ API Docs</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: '/api/v1/openapi.json',
      dom_id: '#swagger-ui',
      deepLinking: true,
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
      layout: 'BaseLayout',
    });
  </script>
</body>
</html>`

func (s *Server) handleOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(openapiSpec))
}

func (s *Server) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(swaggerHTML))
}
