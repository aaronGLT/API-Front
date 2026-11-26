package handlers

import (
	"api/database"
	"api/models"

	"github.com/gofiber/fiber/v3"
)

func GetArtists(c fiber.Ctx) error {
	artists := []models.Artist{}

	if err := database.DB.Order("id").Find(&artists).Error; err != nil {
		return erreur(c, fiber.StatusInternalServerError, "Erreur base de données")
	}
	return c.Status(fiber.StatusOK).JSON(artists)
}
