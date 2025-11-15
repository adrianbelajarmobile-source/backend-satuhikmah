package usecase

import (
	"context"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

type ResultUsecase interface {
	CalculateAndSave(ctx context.Context, userID int, answers []entity.Answer) (entity.Result, error)
}

type resultUsecase struct {
	resultRepo   repository.ResultRepository
	answerRepo   repository.AnswerRepository
	questionRepo repository.QuestionRepository
}

func NewResultUsecase(
	resultRepo repository.ResultRepository,
	answerRepo repository.AnswerRepository,
	questionRepo repository.QuestionRepository,
) ResultUsecase {
	return &resultUsecase{
		resultRepo:   resultRepo,
		answerRepo:   answerRepo,
		questionRepo: questionRepo,
	}
}

func (u *resultUsecase) CalculateAndSave(ctx context.Context, userID int, answers []entity.Answer) (entity.Result, error) {

	//Simpan semua jawaban user
	if err := u.answerRepo.SaveAnswers(ctx, answers); err != nil {
		return entity.Result{}, err
	}

	// Ambil semua pertanyaan berdasarkan id
	questionIDs := make([]int, len(answers))
	for i, ans := range answers {
		questionIDs[i] = ans.QuestionID
	}

	questions, err := u.questionRepo.GetByIDs(ctx, questionIDs)
	if err != nil {
		return entity.Result{}, err
	}

	// Mapping: questionID → Question
	qmap := make(map[int]entity.Question)
	for _, q := range questions {
		qmap[q.ID] = q
	}

	//Kelompokkan skor per core
	coreScores := make(map[int][]float64)

	for _, ans := range answers {
		q := qmap[ans.QuestionID]

		var finalScore float64
		if q.IsNegasi {
			finalScore = float64(6 - ans.Score) // rumus negasi
		} else {
			finalScore = float64(ans.Score)
		}

		coreScores[q.CoreID] = append(coreScores[q.CoreID], finalScore)
	}

	// Hitung persentase tiap core 
	coreResult := make(map[int]float64)

	for coreID, list := range coreScores {
		sum := 0.0
		for _, v := range list {
			sum += v
		}

		avg := sum / float64(len(list)) // rata-rata 7 pertanyaan

		// rumus:
		// Persentase = ((avg - 1) * 100) / 4
		percentage := ((avg - 1.0) * 100.0) / 4.0
		if percentage < 0 {
			percentage = 0
		}

		coreResult[coreID] = percentage
	}

	// ---- 5. Bentuk struct result ----
	result := entity.Result{
		UserID:     userID,
		Core1Score: coreResult[1],
		Core2Score: coreResult[2],
		Core3Score: coreResult[3],
		Core4Score: coreResult[4],
		Core5Score: coreResult[5],
	}

	// ---- 6. Simpan ke DB ----
	saved, err := u.resultRepo.SaveResult(ctx, result)
	if err != nil {
		return entity.Result{}, err
	}

	return saved, nil
}
