package routes

import (
	"github.com/goravel/framework/facades"

	"goravel/app/http/controllers"
)

func Api() {
	userController := controllers.NewUserController()
	postController := controllers.NewPostController()

	facades.Route().Get("/users/{id}", userController.Show)
	facades.Route().Get("/posts", postController.Index)
	facades.Route().Post("/posts", postController.Create)
	facades.Route().Put("/posts/{id}", postController.Update)
	facades.Route().Delete("/posts/{id}", postController.Delete)
}
