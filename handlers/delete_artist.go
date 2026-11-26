package handlers

import (
	"api/database"
	"api/models"

	"github.com/gofiber/fiber/v3"
)

func DeleteArtist(c fiber.Ctx) error {
	artistID, err := parseID(c)
	if err != nil {
		return erreur(c, fiber.StatusBadRequest, "ID invalide")
	}

	result := database.DB.Delete(&models.Artist{}, artistID)
	if result.Error != nil {
		return erreur(c, fiber.StatusInternalServerError, "Erreur base de données")
	}
	if result.RowsAffected == 0 {
		return erreur(c, fiber.StatusNotFound, "Artiste introuvable")
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Artiste supprimé"})
}
