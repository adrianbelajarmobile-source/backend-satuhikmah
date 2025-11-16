package repository

import (
	"context"
	"database/sql"
	"satuhikmah-backend/internal/entity"
	"strconv"
	"strings"
)

type PracticalStepsRepository interface {
	GetByCoreNames(ctx context.Context, coreNames []string) ([]entity.PracticalStep, error)
}

type practicalStepsRepository struct {
	db *sql.DB
}

func NewPracticalStepsRepository(db *sql.DB) PracticalStepsRepository {
	return &practicalStepsRepository{db}
}

func (r *practicalStepsRepository) GetByCoreNames(ctx context.Context, coreNames []string) ([]entity.PracticalStep, error) {
	if len(coreNames) == 0 {
		return nil, nil
	}

	args := make([]interface{}, len(coreNames))
	placeholders := make([]string, len(coreNames))
	for i, name := range coreNames {
		args[i] = name
		placeholders[i] = "$" + strconv.Itoa(i+1)
	}

	query := `
		SELECT cps.id, c.name, cps.step_text
		FROM core_practical_steps cps
		JOIN cores c ON cps.core_id = c.id
		WHERE c.name IN (` + strings.Join(placeholders, ",") + `)
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var steps []entity.PracticalStep
	for rows.Next() {
		var s entity.PracticalStep
		if err := rows.Scan(&s.ID, &s.Core, &s.Step); err != nil {
			return nil, err
		}
		steps = append(steps, s)
	}

	return steps, nil
}
