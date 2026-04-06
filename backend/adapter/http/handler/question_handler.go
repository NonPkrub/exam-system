package handler

import (
	"errors"
	"exam-app/domain/dto"
	"exam-app/domain/entity"
	"exam-app/domain/port"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type QuestionHandler struct {
	svc port.QuestionService
}

func NewQuestionHandler(svc port.QuestionService) *QuestionHandler {
	return &QuestionHandler{svc: svc}
}

func (h *QuestionHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Get("/questions", h.List)
	api.Post("/questions", h.Create)
	api.Delete("/questions/:id", h.Delete)
}

// List godoc
//
//	@Summary		List all questions
//	@Description	Returns all exam questions ordered by running number (IT 08-1)
//	@Tags			questions
//	@Produce		json
//	@Success		200	{array}		entity.Question
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/questions [get]
func (h *QuestionHandler) List(c fiber.Ctx) error {
	questions, err := h.svc.ListQuestions()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(dto.ErrorResponse{Error: err.Error()})
	}
	return c.JSON(questions)
}

// Create godoc
//
//	@Summary		Create a question
//	@Description	Add a new exam question with 4 choices (IT 08-2 → บันทึก)
//	@Tags			questions
//	@Accept			json
//	@Produce		json
//	@Param			question	body		dto.CreateQuestionRequest	true	"Question payload"
//	@Success		201			{object}	entity.Question
//	@Failure		400			{object}	dto.ErrorResponse
//	@Failure		500			{object}	dto.ErrorResponse
//	@Router			/questions [post]
func (h *QuestionHandler) Create(c fiber.Ctx) error {
	var q entity.Question
	if err := c.Bind().JSON(&q); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	created, err := h.svc.AddQuestion(q)
	if err != nil {
		if errors.Is(err, entity.ErrEmptyQuestion) || errors.Is(err, entity.ErrEmptyChoice) {
			return c.Status(fiber.StatusBadRequest).
				JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).
			JSON(dto.ErrorResponse{Error: err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

// Delete godoc
//
//	@Summary		Delete a question
//	@Description	Delete question by ID then renumber remaining questions sequentially
//	@Tags			questions
//	@Produce		json
//	@Param			id	path		int	true	"Question ID"
//	@Success		204	"No Content"
//	@Failure		400	{object}	dto.ErrorResponse
//	@Failure		404	{object}	dto.ErrorResponse
//	@Failure		500	{object}	dto.ErrorResponse
//	@Router			/questions/{id} [delete]
func (h *QuestionHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(dto.ErrorResponse{Error: "invalid id"})
	}

	if err := h.svc.DeleteQuestion(id); err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).
				JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).
			JSON(dto.ErrorResponse{Error: err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
