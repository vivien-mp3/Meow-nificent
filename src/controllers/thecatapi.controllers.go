package controllers

import (
	"meownificent/src/services"
	"meownificent/src/shortcuts"
	"meownificent/src/templates"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	templates.Render(w, http.StatusOK, "home", nil)
}


func ShowRandomCat(w http.ResponseWriter, r *http.Request) {
	model, err := services.GetRandomCatPicture()
	if shortcuts.CheckError(err, "Erreur avec euuuuh") { return }
	templates.Render(w, http.StatusOK, "randomasscat", model[0])
}

func ListCatPicture(w http.ResponseWriter, r *http.Request) {
	model, err := services.GetRandomCatPicture()
	if shortcuts.CheckError(err, "Erreur avec euuuuh") { return }
	templates.Render(w, http.StatusOK, "test", model)
}