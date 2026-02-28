package api_handlers

import (
	"github.com/MarcelArt/aimas/models"
	"github.com/MarcelArt/aimas/repositories"
	"github.com/MarcelArt/aimas/utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type GoldPriceHandler struct {
	BaseCrudHandler[models.GoldPrice, models.GoldPriceDTO, models.GoldPricePage]
	repo repositories.IGoldPriceRepo
}

func NewGoldPriceHandler(repo repositories.IGoldPriceRepo) *GoldPriceHandler {
	return &GoldPriceHandler{
		BaseCrudHandler: BaseCrudHandler[models.GoldPrice, models.GoldPriceDTO, models.GoldPricePage]{
			repo:      repo,
			validator: validator.New(validator.WithRequiredStructEnabled()),
		},
		repo: repo,
	}
}

// Create creates a new gold price
// @Summary Create a new gold price
// @Description Create a new gold price
// @Tags GoldPrice
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param GoldPrice body models.GoldPriceDTO true "GoldPrice data"
// @Success 201 {object} models.GoldPriceDTO
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /gold-price [post]
func (h *GoldPriceHandler) Create(c *fiber.Ctx) error {
	return h.BaseCrudHandler.Create(c)
}

// Read retrieves a list of gold prices
// @Summary Get a list of gold prices
// @Description Get a list of gold prices
// @Tags GoldPrice
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param page query int false "Page"
// @Param size query int false "Size"
// @Param sort query string false "Sort"
// @Param filters query string false "Filter"
// @Success 200 {array} models.GoldPricePage
// @Router /gold-price [get]
func (h *GoldPriceHandler) Read(c *fiber.Ctx) error {
	return h.BaseCrudHandler.Read(c)
}

// Update updates an existing gold price
// @Summary Update an existing gold price
// @Description Update an existing gold price
// @Tags GoldPrice
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "GoldPrice ID"
// @Param GoldPrice body models.GoldPriceDTO true "GoldPrice data"
// @Success 200 {object} models.GoldPriceDTO
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /gold-price/{id} [put]
func (h *GoldPriceHandler) Update(c *fiber.Ctx) error {
	return h.BaseCrudHandler.Update(c)
}

// Delete deletes an existing gold price
// @Summary Delete an existing gold price
// @Description Delete an existing gold price
// @Tags GoldPrice
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "GoldPrice ID"
// @Success 200 {object} models.GoldPrice
// @Failure 500 {object} string
// @Router /gold-price/{id} [delete]
func (h *GoldPriceHandler) Delete(c *fiber.Ctx) error {
	return h.BaseCrudHandler.Delete(c)
}

// GetByID retrieves a gold price by ID
// @Summary Get a gold price by ID
// @Description Get a gold price by ID
// @Tags GoldPrice
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "GoldPrice ID"
// @Success 200 {object} models.GoldPrice
// @Failure 500 {object} string
// @Router /gold-price/{id} [get]
func (h *GoldPriceHandler) GetByID(c *fiber.Ctx) error {
	return h.BaseCrudHandler.GetByID(c)
}

// GetLatest retrieves the latest gold price
// @Summary Get the latest gold price
// @Description Get the latest gold price
// @Tags GoldPrice
// @Accept json
// @Produce json
// @Success 200 {object} models.JSONResponse{items=models.GoldPrice}
// @Failure 500 {object} models.JSONResponse
// @Router /gold-price/latest [get]
func (h *GoldPriceHandler) GetLatest(c *fiber.Ctx) error {
	goldPrice, err := h.repo.GetLatest()
	if err != nil {
		return c.Status(utils.StatusCodeByError(err)).JSON(models.NewJSONResponse(err, "failed to get latest gold price"))
	}
	return c.JSON(models.NewJSONResponse(goldPrice, "Gold prices retrieved successfully"))
}
