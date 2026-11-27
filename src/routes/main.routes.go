package routes

import (
	"meownificent/src/controllers"
	"net/http"
)

func MainRouter() *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("GET /{$}", controllers.ShowRandomCat)
	router.HandleFunc("GET /randomasscat", func(w http.ResponseWriter, r *http.Request) {})

	return router
}


