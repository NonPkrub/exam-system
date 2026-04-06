package usecase_test

import (
	"errors"
	"exam-app/domain/entity"
	"exam-app/usecase"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mock Repository ---

type MockRepo struct{ mock.Mock }

func (m *MockRepo) GetAll() ([]entity.Question, error) {
	args := m.Called()
	return args.Get(0).([]entity.Question), args.Error(1)
}

func (m *MockRepo) Create(q entity.Question) (entity.Question, error) {
	args := m.Called(q)
	return args.Get(0).(entity.Question), args.Error(1)
}

func (m *MockRepo) Delete(id int64) error {
	return m.Called(id).Error(0)
}

func (m *MockRepo) RenumberAll() error {
	return m.Called().Error(0)
}

// --- Tests ---

func TestAddQuestion_Success(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	input := entity.Question{
		Text:    "X + 2 = 4 จงหาค่า X",
		Choice1: "1", Choice2: "2", Choice3: "3", Choice4: "4",
	}
	expected := input
	expected.ID = 1
	expected.Number = 1

	repo.On("Create", input).Return(expected, nil)

	result, err := svc.AddQuestion(input)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	repo.AssertExpectations(t)
}

func TestAddQuestion_ValidationFail_EmptyText(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	_, err := svc.AddQuestion(entity.Question{Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D"})
	assert.ErrorIs(t, err, entity.ErrEmptyQuestion)
	repo.AssertNotCalled(t, "Create")
}

func TestAddQuestion_ValidationFail_EmptyChoice(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	_, err := svc.AddQuestion(entity.Question{Text: "Q?"})
	assert.ErrorIs(t, err, entity.ErrEmptyChoice)
	repo.AssertNotCalled(t, "Create")
}

func TestDeleteQuestion_Success(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	repo.On("Delete", int64(2)).Return(nil)
	repo.On("RenumberAll").Return(nil)

	assert.NoError(t, svc.DeleteQuestion(2))
	repo.AssertExpectations(t)
}

func TestDeleteQuestion_NotFound(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	repo.On("Delete", int64(99)).Return(entity.ErrNotFound)

	err := svc.DeleteQuestion(99)
	assert.ErrorIs(t, err, entity.ErrNotFound)
	repo.AssertNotCalled(t, "RenumberAll")
}

func TestDeleteQuestion_RenumberNotCalledOnError(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	repo.On("Delete", int64(1)).Return(errors.New("db error"))

	err := svc.DeleteQuestion(1)
	assert.Error(t, err)
	repo.AssertNotCalled(t, "RenumberAll")
}

func TestListQuestions_Success(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	expected := []entity.Question{
		{ID: 1, Number: 1, Text: "Q1", Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D"},
		{ID: 2, Number: 2, Text: "Q2", Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D"},
	}
	repo.On("GetAll").Return(expected, nil)

	result, err := svc.ListQuestions()
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, expected, result)
}

func TestListQuestions_DBError(t *testing.T) {
	repo := new(MockRepo)
	svc := usecase.NewQuestionUsecase(repo)

	repo.On("GetAll").Return([]entity.Question{}, errors.New("connection refused"))

	_, err := svc.ListQuestions()
	assert.Error(t, err)
}
