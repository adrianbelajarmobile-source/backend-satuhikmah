package usecase

import (
	"context"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

type ProgramUsecase interface {
	GetProgramsByIDs(ctx context.Context, ids []int) ([]entity.Program, error)
	CreateProgram(ctx context.Context, dto entity.CreateProgramDTO) (int, error)
}

type programUsecase struct {
	programRepo repository.ProgramRepository
}

func NewProgramUsecase(repo repository.ProgramRepository) ProgramUsecase {
	return &programUsecase{programRepo: repo}
}

func (u *programUsecase) GetProgramsByIDs(ctx context.Context, ids []int) ([]entity.Program, error) {
	return u.programRepo.GetProgramsByIDs(ctx, ids)
}

func (u *programUsecase) CreateProgram(ctx context.Context, dto entity.CreateProgramDTO) (int, error) {
	return u.programRepo.CreateProgram(ctx, dto)
}

