package handlers

import (
	"api/database"
	"api/models"

	"github.com/gofiber/fiber/v3"
)

func CreateArtist(c fiber.Ctx) error {
	var artist models.Artist

	if err := c.Bind().Body(&artist); err != nil {
		return erreur(c, fiber.StatusBadRequest, "JSON invalide")
	}
	if artist.Name == "" || artist.Genre == "" {
		return erreur(c, fiber.StatusBadRequest, "Le nom et le genre sont obligatoires")
	}

	artist.ID = 0

	if err := database.DB.Create(&artist).Error; err != nil {
		return erreur(c, fiber.StatusInternalServerError, "Erreur base de données")
	}
	return c.Status(fiber.StatusCreated).JSON(artist)
}
