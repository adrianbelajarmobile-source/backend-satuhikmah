package usecase

import (
	"context"
	"errors"
	"log"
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
	if len(ids) == 0 {
		return []entity.Program{}, nil
	}

	return u.programRepo.GetProgramsByIDs(ctx, ids)
}

func (u *programUsecase) CreateProgram(ctx context.Context, dto entity.CreateProgramDTO) (int, error) {
	if dto.Name == "" {
		return 0, errors.New("program name cannot be empty")
	}

	id, err := u.programRepo.CreateProgram(ctx, dto)
	if err != nil {
		log.Println("error creating program:", err)
		return 0, err
	}

	return id, nil
}
