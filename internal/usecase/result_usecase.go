package usecase

import (
	"context"
	"errors"
	"fmt"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
	"strconv"

	"github.com/lib/pq"
)

type ResultUsecase interface {
	CalculateAndSave(ctx context.Context, userID int, answers []entity.Answer) (entity.Result, error)
	GetWeaknessesByUserID(ctx context.Context, userID string) ([]string, error)
	SetPracticalStepsUsecase(ps PracticalStepsUsecase)
}

type resultUsecase struct {
	resultRepo   repository.ResultRepository
	questionRepo repository.QuestionRepository
	psUsecase    PracticalStepsUsecase
}

func NewResultUsecase(
	resultRepo repository.ResultRepository,
	questionRepo repository.QuestionRepository,
	ps PracticalStepsUsecase,
) ResultUsecase {
	return &resultUsecase{
		resultRepo:   resultRepo,
		questionRepo: questionRepo,
		psUsecase:    ps,
	}
}

func (u *resultUsecase) SetPracticalStepsUsecase(ps PracticalStepsUsecase) {
	u.psUsecase = ps
}

func (u *resultUsecase) CalculateAndSave(ctx context.Context, userID int, answers []entity.Answer) (entity.Result, error) {
	if len(answers) == 0 {
		return entity.Result{}, errors.New("answers cannot be empty")
	}

	questions, cores, err := u.questionRepo.GetAllQuestions(ctx)
	if err != nil {
		return entity.Result{}, fmt.Errorf("failed to get questions: %w", err)
	}

	questionMap := make(map[int]entity.Question)
	for _, q := range questions {
		questionMap[q.ID] = q
	}

	coreScores := make(map[int][]float64)
	for _, ans := range answers {
		q, ok := questionMap[ans.QuestionID]
		if !ok {
			continue 
		}

		var finalScore float64
		if q.IsNegasi {
			finalScore = 6 - float64(ans.Score)
		} else {
			finalScore = float64(ans.Score)
		}

		coreScores[q.CoreID] = append(coreScores[q.CoreID], finalScore)
	}

	corePercentages := make(map[int]float64)
	strengths := []string{}
	weaknesses := []string{}
	for _, c := range cores {
		scores := coreScores[c.ID]
		if len(scores) == 0 {
			corePercentages[c.ID] = 0 
			continue
		}

		sum := 0.0
		for _, s := range scores {
			sum += s
		}
		avg := sum / float64(len(scores))
		percentage := (avg - 1) * 100 / 4
		corePercentages[c.ID] = percentage

		if avg >= 4 {
			strengths = append(strengths, c.Name)
		} else {
			weaknesses = append(weaknesses, c.Name)
		}
	}

	practicalSteps := []string{}
	if u.psUsecase != nil && len(weaknesses) > 0 {
		psList, err := u.psUsecase.GetStepsByWeaknesses(ctx, weaknesses)
		if err != nil {
			return entity.Result{}, fmt.Errorf("failed to get practical steps: %w", err)
		}
		for _, ps := range psList {
			practicalSteps = append(practicalSteps, ps.Step)
		}
	}

	recommendedPrograms := pq.Int64Array{}
	for _, w := range weaknesses {
		progs, err := u.resultRepo.GetProgramsByCoreName(ctx, w)
		if err != nil {
			return entity.Result{}, fmt.Errorf("failed to get recommended programs: %w", err)
		}
		for _, p := range progs {
			recommendedPrograms = append(recommendedPrograms, int64(p))
		}
	}

	result := entity.Result{
		UserID:              userID,
		Core1Score:          corePercentages[1],
		Core2Score:          corePercentages[2],
		Core3Score:          corePercentages[3],
		Core4Score:          corePercentages[4],
		Core5Score:          corePercentages[5],
		Strengths:           strengths,
		Weaknesses:          weaknesses,
		PracticalSteps:      practicalSteps,
		RecommendedPrograms: recommendedPrograms,
	}

	return u.resultRepo.SaveResult(ctx, result)
}

func (u *resultUsecase) GetWeaknessesByUserID(ctx context.Context, userID string) ([]string, error) {
	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	res, err := u.resultRepo.GetResultByUserID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to get result: %w", err)
	}

	return res.Weaknesses, nil
}
