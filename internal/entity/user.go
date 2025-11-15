package entity

type Gender string

const (
	Male   Gender = "male"
	Female Gender = "female"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	PhoneNumber string `json:"phone_number"`
	Gender      Gender `json:"gender"`
}

