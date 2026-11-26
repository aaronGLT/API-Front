package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func erreur(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{"erreur": message})
}

func parseID(c fiber.Ctx) (int, error) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return 0, err
	}
	if id <= 0 {
		return 0, errors.New("ID invalide")
	}
	return id, nil
}
