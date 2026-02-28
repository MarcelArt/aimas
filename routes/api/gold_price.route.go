package api_routes

import (
	"github.com/MarcelArt/aimas/database"
	api_handlers "github.com/MarcelArt/aimas/handlers/api"
	"github.com/MarcelArt/aimas/middlewares"
	"github.com/MarcelArt/aimas/repositories"
	"github.com/gofiber/fiber/v2"
)

func SetupGoldPriceRoutes(api fiber.Router) {
	h := api_handlers.NewGoldPriceHandler(repositories.NewGoldPriceRepo(database.GetDB()))

	g := api.Group("/gold-price")
	g.Get("/", h.Read)
	g.Get("/latest", h.GetLatest)
	g.Get("/:id", h.GetByID)

	g.Post("/", middlewares.SimpleAuthn, h.Create)

	// g.Put("/:id", middlewares.SimpleAuthn, h.Update)
	// g.Delete("/:id", middlewares.SimpleAuthn, h.Delete)
}
