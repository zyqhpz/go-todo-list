package router

import (
	"context"
	"go-todo-list/model"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes() (*chi.Mux, error) {
	r := chi.NewMux()
	config := huma.DefaultConfig("To-Do API", "1.0.0")

	api := humachi.New(r, config)

	huma.Get(api, "/", func(ctx context.Context, input *struct{}) (*model.ResponseBase, error) {
		resp := &model.ResponseBase{}
		resp.Body.Data = "The API is live!"
		return resp, nil
	})

	huma.Get(api, "/tasks", GetTasks)
	huma.Get(api, "/tasks/{id}", GetTaskById)
	huma.Post(api, "/tasks", CreateTask)
	huma.Put(api, "/tasks/{id}", UpdateTask)
	huma.Delete(api, "/tasks/{id}", DeleteTask)

	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<!DOCTYPE html>
				<html lang="en">
				<head>
				<meta charset="utf-8" />
				<meta name="viewport" content="width=device-width, initial-scale=1" />
				<meta name="description" content="SwaggerUI" />
				<title>SwaggerUI</title>
				<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css" />
				</head>
				<body>
				<div id="swagger-ui"></div>
				<script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js" crossorigin></script>
				<script>
				window.onload = () => {
					window.ui = SwaggerUIBundle({
					url: '/openapi.json',
					dom_id: '#swagger-ui',
					});
				};
				</script>
				</body>
			</html>`))
	})

	return r, nil
}
