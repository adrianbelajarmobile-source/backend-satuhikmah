package entity

import "github.com/lib/pq"

type Result struct {
    ID          int     `json:"id"`
    UserID      int     `json:"user_id"`
    Core1Score  float64 `json:"core1_score"`
    Core2Score  float64 `json:"core2_score"`
    Core3Score  float64 `json:"core3_score"`
    Core4Score  float64 `json:"core4_score"`
    Core5Score  float64 `json:"core5_score"`
    Strengths          []string `json:"strengths,omitempty"`
	Weaknesses         []string `json:"weaknesses,omitempty"`
	PracticalSteps     []string `json:"practical_steps,omitempty"`
	RecommendedPrograms pq.Int64Array `json:"recommended_programs,omitempty" db:"recommended_programs"`
}

