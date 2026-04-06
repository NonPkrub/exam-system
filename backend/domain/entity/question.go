package entity

type Question struct {
	ID      int64  `json:"id"`
	Number  int    `json:"number"`
	Text    string `json:"text"`
	Choice1 string `json:"choice1"`
	Choice2 string `json:"choice2"`
	Choice3 string `json:"choice3"`
	Choice4 string `json:"choice4"`
}

func (q *Question) Validate() error {
	if q.Text == "" {
		return ErrEmptyQuestion
	}
	if q.Choice1 == "" || q.Choice2 == "" || q.Choice3 == "" || q.Choice4 == "" {
		return ErrEmptyChoice
	}
	return nil
}
