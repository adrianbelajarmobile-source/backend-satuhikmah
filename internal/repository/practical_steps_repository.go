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
	clean := make([]string, 0, len(coreNames))
	for _, n := range coreNames {
		if s := strings.TrimSpace(n); s != "" {
			clean = append(clean, s)
		}
	}
	if len(clean) == 0 {
		return []entity.PracticalStep{}, nil
	}

	args := make([]interface{}, len(clean))
	placeholders := make([]string, len(clean))
	for i, name := range clean {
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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return steps, nil
}
