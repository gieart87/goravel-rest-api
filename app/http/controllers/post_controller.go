package controllers

import (
	"time"

	"github.com/goravel/framework/contracts/http"
)

type PostController struct {
	// Dependent services
}

func NewPostController() *PostController {
	return &PostController{
		// Inject services
	}
}

func (r *PostController) Index(ctx http.Context) http.Response {
	return ctx.Response().Json(http.StatusOK, http.Json{
		"posts": []map[string]interface{}{
			{"id": 1, "title": "Hello World", "body": "Hello world description", "publish_date": time.Now().Format(time.RFC3339)},
			{"id": 2, "title": "Hello Goravel", "body": "Hello goravel description", "publish_date": time.Now().Format(time.RFC3339)},
		},
	})
}

func (r *PostController) Create(ctx http.Context) http.Response {
	return ctx.Response().Json(http.StatusCreated, http.Json{
		"code":    http.StatusCreated,
		"message": "Post created.",
	})
}

func (r *PostController) Update(ctx http.Context) http.Response {
	return ctx.Response().Json(http.StatusOK, http.Json{
		"code":    http.StatusOK,
		"message": "Post updated.",
	})
}

func (r *PostController) Delete(ctx http.Context) http.Response {
	return ctx.Response().Json(http.StatusNoContent, http.Json{
		"code":    http.StatusNoContent,
		"message": "Post deleted.",
	})
}
