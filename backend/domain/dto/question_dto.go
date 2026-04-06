package dto

type CreateQuestionRequest struct {
	Text    string `json:"text"    example:"X + 2 = 4 จงหาค่า X"`
	Choice1 string `json:"choice1" example:"1"`
	Choice2 string `json:"choice2" example:"2"`
	Choice3 string `json:"choice3" example:"3"`
	Choice4 string `json:"choice4" example:"4"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"question not found"`
}
