package usecase

import (
	"context"
	"errors"
	"log"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

type PracticalStepsUsecase interface {
	GetStepsByWeaknesses(ctx context.Context, weaknesses []string) ([]entity.PracticalStep, error)
	GetCoresByUserResult(ctx context.Context, userID string) ([]string, error)
}

type practicalStepsUsecase struct {
	psRepo        repository.PracticalStepsRepository
	resultUsecase ResultUsecase
}

func NewPracticalStepsUsecase(psRepo repository.PracticalStepsRepository, ruc ResultUsecase) PracticalStepsUsecase {
	return &practicalStepsUsecase{
		psRepo:        psRepo,
		resultUsecase: ruc,
	}
}

func (u *practicalStepsUsecase) GetStepsByWeaknesses(ctx context.Context, weaknesses []string) ([]entity.PracticalStep, error) {
	if len(weaknesses) == 0 {
		return nil, errors.New("weaknesses cannot be empty")
	}

	steps, err := u.psRepo.GetByCoreNames(ctx, weaknesses)
	if err != nil {
		log.Println("error fetching practical steps:", err)
		return nil, err
	}

	return steps, nil
}

func (u *practicalStepsUsecase) GetCoresByUserResult(ctx context.Context, userID string) ([]string, error) {
	cores, err := u.resultUsecase.GetWeaknessesByUserID(ctx, userID)
	if err != nil {
		log.Println("error getting cores from result:", err)
		return nil, err
	}
	return cores, nil
}
