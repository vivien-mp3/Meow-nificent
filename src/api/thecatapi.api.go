package api

import (
	"encoding/json"
	"meownificent/src/models"
	"meownificent/src/shortcuts"
	"net/http"
	"time"
)

const (
	CatURL = "https://api.thecatapi.com/v1"
)

var client = http.Client{
	Timeout: 5 * time.Second,
}

func get(URL, endpoint string, dest any) error {
	request, requestErr := http.NewRequest(http.MethodGet, URL + endpoint, nil)

	if shortcuts.CheckError(requestErr, "Une erreur s'est passé durant la requête.") { return requestErr }



	request.Header.Set("X-Api-Key", "live_hiSfUG0FdCVgunPGTkcNaDcp6NUKsV3Rt9aRdC3By4bkuoebknCrLpqWkRY7VTQg")

	response, responseErr := client.Do(request)
	if shortcuts.CheckError(responseErr, "Une erreur s'est passé durant la réponse.") { return responseErr }

	defer response.Body.Close()

	err := json.NewDecoder(response.Body).Decode(dest)
	if shortcuts.CheckError(err, "Une erreur s'est avec le json.") { return err }
	
	return nil
}

func GetRandomCatPicture() ([]models.CatPicture, error) {
	var picture []models.CatPicture
	err := get(CatURL, "/images/search?limit=1&order=RAND", &picture)
	if shortcuts.CheckError(err, "Une erreur s'est produite, le model n'a pas pu être copié") { return picture, err }

	return picture, nil

}

func GetCatPictures() ([]models.CatPicture, error) {
	var picture []models.CatPicture
	err := get(CatURL, "/images/search?&order=ASC", &picture)
	if shortcuts.CheckError(err, "Une erreur s'est produite, le model n'a pas pu être copié") { return picture, err }

	return picture, nil

}