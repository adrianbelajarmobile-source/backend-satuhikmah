package usecase

import (
	"context"
	"fmt"
	"log"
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
	questions, cores, err := u.repo.GetAllQuestions(ctx)
	if err != nil {
		log.Println("questionUsecase.GetAll: repo.GetAllQuestions error:", err)
		return nil, nil, fmt.Errorf("failed to get questions: %w", err)
	}
	return questions, cores, nil
}
