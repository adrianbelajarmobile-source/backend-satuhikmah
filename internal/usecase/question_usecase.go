package usecase

import (
	"context"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

type QuestionUsecase interface {
	GetAll(ctx context.Context) ([]entity.Question, []entity.Core, error)
}

type questionUsecase struct {
	repo repository.QuestionRepository
}

func NewQuestionUsecase(r repository.QuestionRepository) *questionUsecase {
	return &questionUsecase{r}
}

func (u *questionUsecase) GetAll(ctx context.Context) ([]entity.Question, []entity.Core, error) {
	return u.repo.GetAllQuestions(ctx)
}
