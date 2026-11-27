package services

import (
	"meownificent/src/api"
	"meownificent/src/models"
)

func GetRandomCatPicture() ([]models.CatPicture, error) {
	return api.GetRandomCatPicture()
}