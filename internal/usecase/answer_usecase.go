package usecase

import (
	"context"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

type AnswerUsecase interface {
	Save(ctx context.Context, answers []entity.Answer) error
}

type answerUsecase struct {
	repo repository.AnswerRepository
}

func NewAnswerUsecase(r repository.AnswerRepository) AnswerUsecase {
	return &answerUsecase{r}
}

func (u *answerUsecase) Save(ctx context.Context, answers []entity.Answer) error {
	return u.repo.SaveAnswers(ctx, answers)
}

