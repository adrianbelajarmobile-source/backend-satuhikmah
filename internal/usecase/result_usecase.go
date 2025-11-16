package usecase

import (
	"context"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

// interface ResultUsecase
type ResultUsecase interface {
	CalculateAndSave(ctx context.Context, userID int, answers []entity.Answer) (entity.Result, error)
	GetWeaknessesByUserID(ctx context.Context, userID string) ([]string, error)
	SetPracticalStepsUsecase(ps PracticalStepsUsecase)
}

// implementasi
type resultUsecase struct {
	resultRepo repository.ResultRepository
	psUsecase  PracticalStepsUsecase
}

// constructor
func NewResultUsecase(resultRepo repository.ResultRepository, ps PracticalStepsUsecase) ResultUsecase {
	return &resultUsecase{
		resultRepo: resultRepo,
		psUsecase:  ps,
	}
}

// setter untuk injeksi PracticalStepsUsecase
func (u *resultUsecase) SetPracticalStepsUsecase(ps PracticalStepsUsecase) {
	u.psUsecase = ps
}

// hitung skor & simpan result
func (u *resultUsecase) CalculateAndSave(ctx context.Context, userID int, answers []entity.Answer) (entity.Result, error) {
	// Dummy logic
	weaknesses := []string{"Identity", "Attachment"}

	// PracticalSteps hanya diambil jika psUsecase ada
	practicalSteps := []string{}
	if u.psUsecase != nil {
		psList, _ := u.psUsecase.GetStepsByWeaknesses(ctx, weaknesses)
		for _, ps := range psList {
			practicalSteps = append(practicalSteps, ps.Step)
		}
	}

	// Recommended Programs
	recommendedPrograms := []int{}
	for _, w := range weaknesses {
		progs, _ := u.resultRepo.GetProgramsByCoreName(ctx, w)
		recommendedPrograms = append(recommendedPrograms, progs...)
	}

	result := entity.Result{
		UserID:              userID,
		Core1Score:          70,
		Core2Score:          60,
		Core3Score:          80,
		Core4Score:          55,
		Core5Score:          90,
		Strengths:           []string{"Purpose", "Values & Character"},
		Weaknesses:          weaknesses,
		PracticalSteps:      practicalSteps,
		RecommendedPrograms: recommendedPrograms,
	}

	return u.resultRepo.SaveResult(ctx, result)
}

// method untuk PracticalStepsUsecase
func (u *resultUsecase) GetWeaknessesByUserID(ctx context.Context, userID string) ([]string, error) {
	return []string{"Identity", "Attachment"}, nil
}
