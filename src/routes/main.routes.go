package routes

import (
	"meownificent/src/controllers"
	"net/http"
)

func MainRouter() *http.ServeMux {
	router := http.NewServeMux()

	fs := http.FileServer(http.Dir("assets"))
	router.Handle("GET /static/", http.StripPrefix("/static/", fs))

	router.HandleFunc("GET /{$}", controllers.HomeHandler)
	router.HandleFunc("GET /randomasscat", controllers.ShowRandomCat)
	router.HandleFunc("GET /search", controllers.ListCatPicture)

	return router
}


