package handlers

import (
	"api/database"
	"api/models"
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func UpdateArtist(c fiber.Ctx) error {
	artistID, err := parseID(c)
	if err != nil {
		return erreur(c, fiber.StatusBadRequest, "ID invalide")
	}

	var artistModifie models.Artist
	if err := c.Bind().Body(&artistModifie); err != nil {
		return erreur(c, fiber.StatusBadRequest, "JSON invalide")
	}
	if artistModifie.Name == "" || artistModifie.Genre == "" {
		return erreur(c, fiber.StatusBadRequest, "Le nom et le genre sont obligatoires")
	}

	var artist models.Artist
	if err := database.DB.First(&artist, artistID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return erreur(c, fiber.StatusNotFound, "Artiste introuvable")
		}
		return erreur(c, fiber.StatusInternalServerError, "Erreur base de données")
	}

	artist.Name = artistModifie.Name
	artist.Genre = artistModifie.Genre

	if err := database.DB.Save(&artist).Error; err != nil {
		return erreur(c, fiber.StatusInternalServerError, "Erreur base de données")
	}
	return c.Status(fiber.StatusOK).JSON(artist)
}
