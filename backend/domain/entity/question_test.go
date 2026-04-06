package entity_test

import (
	"exam-app/domain/entity"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuestion_Validate_Success(t *testing.T) {
	q := entity.Question{
		Text:    "X + 2 = 4 จงหาค่า X",
		Choice1: "1", Choice2: "2", Choice3: "3", Choice4: "4",
	}
	assert.NoError(t, q.Validate())
}

func TestQuestion_Validate_EmptyText(t *testing.T) {
	q := entity.Question{
		Choice1: "A", Choice2: "B", Choice3: "C", Choice4: "D",
	}
	assert.ErrorIs(t, q.Validate(), entity.ErrEmptyQuestion)
}

func TestQuestion_Validate_MissingOneChoice(t *testing.T) {
	q := entity.Question{
		Text:    "Q?",
		Choice1: "A", Choice2: "", Choice3: "C", Choice4: "D",
	}
	assert.ErrorIs(t, q.Validate(), entity.ErrEmptyChoice)
}

func TestQuestion_Validate_AllChoicesMissing(t *testing.T) {
	q := entity.Question{Text: "Q?"}
	assert.ErrorIs(t, q.Validate(), entity.ErrEmptyChoice)
}
