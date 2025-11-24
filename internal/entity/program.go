package entity

type Program struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	PhoneNumber string `json:"phone_number"`
}

type ProgramCoreTag struct {
	ProgramID int `json:"program_id"`
	CoreID    int `json:"core_id"`
}

type CreateProgramDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	PhoneNumber string `json:"phone_number"`
	CoreIDs     []int  `json:"core_ids"` 
}