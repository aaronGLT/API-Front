package routes

import (
	"api/handlers"

	"github.com/gofiber/fiber/v3"
)

func ArtistRoutes(app *fiber.App) {
	app.Get("/artists", handlers.GetArtists)
	app.Get("/artists/:id", handlers.GetArtist)
	app.Post("/artists", handlers.CreateArtist)
	app.Put("/artists/:id", handlers.UpdateArtist)
	app.Delete("/artists/:id", handlers.DeleteArtist)
}