package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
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
	if len(answers) == 0 {
		return errors.New("answers cannot be empty")
	}

	for _, ans := range answers {
		if ans.Score < 0 || ans.Score > 5 {
			return fmt.Errorf("invalid score for question %d", ans.QuestionID)
		}
	}

	if err := u.repo.SaveAnswers(ctx, answers); err != nil {
		log.Println("error saving answers:", err)
		return fmt.Errorf("failed to save answers: %w", err)
	}

	return nil
}