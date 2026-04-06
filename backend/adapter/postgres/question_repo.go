package postgres

import (
	"exam-app/domain/entity"
	"exam-app/domain/port"

	"gorm.io/gorm"
)

type questionModel struct {
	gorm.Model
	Number  int    `gorm:"not null;index"`
	Text    string `gorm:"not null"`
	Choice1 string `gorm:"not null"`
	Choice2 string `gorm:"not null"`
	Choice3 string `gorm:"not null"`
	Choice4 string `gorm:"not null"`
}

func (questionModel) TableName() string { return "questions" }

type postgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) port.QuestionRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetAll() ([]entity.Question, error) {
	var models []questionModel
	if err := r.db.Order("number asc").Find(&models).Error; err != nil {
		return nil, err
	}

	questions := make([]entity.Question, len(models))
	for i, m := range models {
		questions[i] = toDomain(m)
	}
	return questions, nil
}

func (r *postgresRepository) Create(q entity.Question) (entity.Question, error) {
	var maxNumber int
	r.db.Model(&questionModel{}).Select("COALESCE(MAX(number), 0)").Scan(&maxNumber)
	q.Number = maxNumber + 1

	m := fromDomain(q)
	if err := r.db.Create(&m).Error; err != nil {
		return entity.Question{}, err
	}

	q.ID = int64(m.ID)
	return q, nil
}

func (r *postgresRepository) Delete(id int64) error {
	result := r.db.Delete(&questionModel{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *postgresRepository) RenumberAll() error {
	return r.db.Exec(`
		WITH ordered AS (
			SELECT id, ROW_NUMBER() OVER (ORDER BY number ASC) AS new_number
			FROM questions
			WHERE deleted_at IS NULL
		)
		UPDATE questions
		   SET number = ordered.new_number
		  FROM ordered
		 WHERE questions.id = ordered.id
	`).Error
}

func toDomain(m questionModel) entity.Question {
	return entity.Question{
		ID:      int64(m.ID),
		Number:  m.Number,
		Text:    m.Text,
		Choice1: m.Choice1,
		Choice2: m.Choice2,
		Choice3: m.Choice3,
		Choice4: m.Choice4,
	}
}

func fromDomain(q entity.Question) questionModel {
	return questionModel{
		Number:  q.Number,
		Text:    q.Text,
		Choice1: q.Choice1,
		Choice2: q.Choice2,
		Choice3: q.Choice3,
		Choice4: q.Choice4,
	}
}
