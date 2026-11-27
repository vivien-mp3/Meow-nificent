package controllers

import (
	"meownificent/src/services"
	"meownificent/src/shortcuts"
	"meownificent/src/templates"
	"net/http"
)

func ShowRandomCat(w http.ResponseWriter, r *http.Request) {
	model, err := services.GetRandomCatPicture()
	if shortcuts.CheckError(err, "Erreur avec euuuuh") { return }
	templates.Render(w, http.StatusOK, "test", model[0])
}