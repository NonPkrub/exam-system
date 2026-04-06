package usecase

import (
	"exam-app/domain/entity"
	"exam-app/domain/port"
)

type QuestionUsecaseImpl struct {
	repo port.QuestionRepository
}

func NewQuestionUsecase(repo port.QuestionRepository) port.QuestionService {
	return &QuestionUsecaseImpl{repo: repo}
}

func (s *QuestionUsecaseImpl) ListQuestions() ([]entity.Question, error) {
	return s.repo.GetAll()
}

func (s *QuestionUsecaseImpl) AddQuestion(q entity.Question) (entity.Question, error) {
	if err := q.Validate(); err != nil {
		return entity.Question{}, err
	}
	return s.repo.Create(q)
}

func (s *QuestionUsecaseImpl) DeleteQuestion(id int64) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	return s.repo.RenumberAll()
}
