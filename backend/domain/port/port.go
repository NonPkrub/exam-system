package port

import "exam-app/domain/entity"

type QuestionRepository interface {
	GetAll() ([]entity.Question, error)
	Create(q entity.Question) (entity.Question, error)
	Delete(id int64) error
	RenumberAll() error
}

type QuestionService interface {
	ListQuestions() ([]entity.Question, error)
	AddQuestion(q entity.Question) (entity.Question, error)
	DeleteQuestion(id int64) error
}
