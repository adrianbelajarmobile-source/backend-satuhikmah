package entity

type Result struct {
    ID          int     `json:"id"`
    UserID      int     `json:"user_id"`
    Core1Score  float64 `json:"core1_score"`
    Core2Score  float64 `json:"core2_score"`
    Core3Score  float64 `json:"core3_score"`
    Core4Score  float64 `json:"core4_score"`
    Core5Score  float64 `json:"core5_score"`
    Strengths           []string `json:"strengths"`           
    Weaknesses          []string `json:"weaknesses"`         
    PracticalSteps      []string `json:"practical_steps"`    
    RecommendedPrograms []int    `json:"recommended_programs"` 
}