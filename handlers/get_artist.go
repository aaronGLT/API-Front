package handlers

import (
	"api/database"
	"api/models"
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func GetArtist(c fiber.Ctx) error {
	artistID, err := parseID(c)
	if err != nil {
		return erreur(c, fiber.StatusBadRequest, "ID invalide")
	}

	var artist models.Artist
	if err := database.DB.First(&artist, artistID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return erreur(c, fiber.StatusNotFound, "Artiste introuvable")
		}
		return erreur(c, fiber.StatusInternalServerError, "Erreur base de données")
	}
	return c.Status(fiber.StatusOK).JSON(artist)
}
