package handler_test

import (
	"bytes"
	"encoding/json"
	"exam-app/adapter/http/handler"
	"exam-app/domain/entity"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Service ---

type MockService struct{ mock.Mock }

func (m *MockService) ListQuestions() ([]entity.Question, error) {
	args := m.Called()
	return args.Get(0).([]entity.Question), args.Error(1)
}

func (m *MockService) AddQuestion(q entity.Question) (entity.Question, error) {
	args := m.Called(q)
	return args.Get(0).(entity.Question), args.Error(1)
}

func (m *MockService) DeleteQuestion(id int64) error {
	return m.Called(id).Error(0)
}

// --- Test helpers ---

func newApp(svc *MockService) *fiber.App {
	app := fiber.New()
	h := handler.NewQuestionHandler(svc)
	h.RegisterRoutes(app)
	return app
}

func request(app *fiber.App, method, url string, body any) *http.Response {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, url, r)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	return resp
}

// --- Tests ---

func TestList_OK(t *testing.T) {
	svc := new(MockService)
	qs := []entity.Question{
		{ID: 1, Number: 1, Text: "Q1", Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D"},
		{ID: 2, Number: 2, Text: "Q2", Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D"},
	}
	svc.On("ListQuestions").Return(qs, nil)

	resp := request(newApp(svc), http.MethodGet, "/api/questions", nil)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var result []entity.Question
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result, 2)
	assert.Equal(t, "Q1", result[0].Text)
}

func TestList_Empty(t *testing.T) {
	svc := new(MockService)
	svc.On("ListQuestions").Return([]entity.Question{}, nil)

	resp := request(newApp(svc), http.MethodGet, "/api/questions", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCreate_Success(t *testing.T) {
	svc := new(MockService)
	input := entity.Question{
		Text: "Q?", Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D",
	}
	created := input
	created.ID = 1
	created.Number = 1

	svc.On("AddQuestion", input).Return(created, nil)

	resp := request(newApp(svc), http.MethodPost, "/api/questions", input)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var result entity.Question
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, int64(1), result.ID)
	assert.Equal(t, 1, result.Number)
}

func TestCreate_EmptyText_BadRequest(t *testing.T) {
	svc := new(MockService)
	input := entity.Question{Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D"}
	svc.On("AddQuestion", input).Return(entity.Question{}, entity.ErrEmptyQuestion)

	resp := request(newApp(svc), http.MethodPost, "/api/questions", input)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestCreate_EmptyChoices_BadRequest(t *testing.T) {
	svc := new(MockService)
	input := entity.Question{Text: "Q?"}
	svc.On("AddQuestion", input).Return(entity.Question{}, entity.ErrEmptyChoice)

	resp := request(newApp(svc), http.MethodPost, "/api/questions", input)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDelete_Success(t *testing.T) {
	svc := new(MockService)
	svc.On("DeleteQuestion", int64(1)).Return(nil)

	resp := request(newApp(svc), http.MethodDelete, "/api/questions/1", nil)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestDelete_NotFound(t *testing.T) {
	svc := new(MockService)
	svc.On("DeleteQuestion", int64(99)).Return(entity.ErrNotFound)

	resp := request(newApp(svc), http.MethodDelete, "/api/questions/99", nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestDelete_InvalidID(t *testing.T) {
	svc := new(MockService)

	resp := request(newApp(svc), http.MethodDelete, "/api/questions/abc", nil)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
