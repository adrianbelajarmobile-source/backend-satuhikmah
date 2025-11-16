package usecase

import (
	"context"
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
	return u.psRepo.GetByCoreNames(ctx, weaknesses)
}

func (u *practicalStepsUsecase) GetCoresByUserResult(ctx context.Context, userID string) ([]string, error) {
	return u.resultUsecase.GetWeaknessesByUserID(ctx, userID)
}
