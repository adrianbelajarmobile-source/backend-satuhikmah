package repository

import (
	"context"
	"database/sql"
	"satuhikmah-backend/internal/entity"

	"github.com/lib/pq"
)

type ResultRepository interface {
	SaveResult(ctx context.Context, res entity.Result) (entity.Result, error)
	GetProgramsByCoreName(ctx context.Context, coreName string) ([]int, error)
	GetResultByUserID(ctx context.Context, userID int) (*entity.Result, error)
}

type resultRepository struct {
	db *sql.DB
}

func NewResultRepository(db *sql.DB) ResultRepository {
	return &resultRepository{db}
}

func (r *resultRepository) SaveResult(ctx context.Context, res entity.Result) (entity.Result, error) {
	query := `
        INSERT INTO results 
        (user_id, core1_score, core2_score, core3_score, core4_score, core5_score,
         strengths, weaknesses, practical_steps, recommended_programs)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
        RETURNING id
    `

	err := r.db.QueryRowContext(
		ctx, query,
		res.UserID,
		res.Core1Score,
		res.Core2Score,
		res.Core3Score,
		res.Core4Score,
		res.Core5Score,
		pq.Array(res.Strengths),
		pq.Array(res.Weaknesses),
		pq.Array(res.PracticalSteps),
		pq.Array(res.RecommendedPrograms),
	).Scan(&res.ID)

	if err != nil {
		return res, err
	}

	return res, nil
}

func (r *resultRepository) GetProgramsByCoreName(ctx context.Context, coreName string) ([]int, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT DISTINCT p.id
        FROM programs p
        JOIN program_core_tags pct ON p.id = pct.program_id
        JOIN cores c ON pct.core_id = c.id
        WHERE c.name = $1
    `, coreName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var programIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		programIDs = append(programIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return programIDs, nil
}

func (r *resultRepository) GetResultByUserID(ctx context.Context, userID int) (*entity.Result, error) {
	row := r.db.QueryRowContext(ctx, `
        SELECT id, user_id, core1_score, core2_score, core3_score, core4_score, core5_score,
               strengths, weaknesses, practical_steps, recommended_programs
        FROM results
        WHERE user_id = $1
        ORDER BY id DESC LIMIT 1
    `, userID)

	var res entity.Result
	err := row.Scan(
		&res.ID,
		&res.UserID,
		&res.Core1Score,
		&res.Core2Score,
		&res.Core3Score,
		&res.Core4Score,
		&res.Core5Score,
		pq.Array(&res.Strengths),
		pq.Array(&res.Weaknesses),
		pq.Array(&res.PracticalSteps),
		&res.RecommendedPrograms,
	)

	if err != nil {
		return nil, err
	}

	return &res, nil
}
