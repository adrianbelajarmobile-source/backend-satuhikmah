package entity

type Question struct {
	ID       int    `json:"id"`
	CoreID   int    `json:"core_id"`
	Text     string `json:"text"`
	Position int    `json:"position"`
	IsNegasi bool   `json:"is_negasi"`
}


