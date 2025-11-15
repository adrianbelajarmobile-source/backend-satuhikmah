package repository

import (
	"context"
	"database/sql"
	"satuhikmah-backend/internal/entity"
)

type ResultRepository interface {
	SaveResult(ctx context.Context, res entity.Result) (entity.Result, error)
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
        (user_id, core1_score, core2_score, core3_score, core4_score, core5_score)
        VALUES ($1,$2,$3,$4,$5,$6)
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
    ).Scan(&res.ID)

    return res, err
}


