package handler

import (
	"context"
	"strconv"
	"time"

	"github.com/anikSomjitchob/accountSave/internal/model"
	"github.com/anikSomjitchob/accountSave/internal/service"
	"github.com/gofiber/fiber/v2"
)

type PersonHandler struct {
	service service.PersonService
}

func NewPersonHandler(s service.PersonService) *PersonHandler {
	return &PersonHandler{service: s}
}

func (h *PersonHandler) List(c *fiber.Ctx) error {
	ctx := context.Background()
	people, err := h.service.List(ctx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(people)
}

func (h *PersonHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx := context.Background()
	p, err := h.service.Get(ctx, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(p)
}

type createReq struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Address   string `json:"address"`
	BirthDate string `json:"birth_date"`
}

func (h *PersonHandler) Create(c *fiber.Ctx) error {
	var req createReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	bd, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "birth_date invalid"})
	}
	p := &model.Person{FirstName: req.FirstName, LastName: req.LastName, Address: req.Address, BirthDate: bd}
	ctx := context.Background()
	id, err := h.service.Create(ctx, p)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}
