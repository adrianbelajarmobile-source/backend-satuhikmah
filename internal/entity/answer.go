package entity

type Answer struct {
	ID         int `json:"id"`
	UserID     int `json:"user_id"`
	QuestionID int `json:"question_id"`
	Score      int `json:"score"`
}

type SaveAnswersRequest struct {
	UserID  int `json:"user_id"`
	Answers []AnswerInput `json:"answers"`
}

type AnswerInput struct {
	QuestionID int `json:"question_id"`
	Score      int `json:"score"`
}
