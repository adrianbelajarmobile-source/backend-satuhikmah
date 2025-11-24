package repository

import (
	"context"
	"database/sql"
	"fmt"
	"satuhikmah-backend/internal/entity"
	"strings"
)

type ProgramRepository interface {
	GetProgramsByIDs(ctx context.Context, ids []int) ([]entity.Program, error)
	CreateProgram(ctx context.Context, dto entity.CreateProgramDTO) (int, error)
}

type programRepository struct {
	db *sql.DB
}

func NewProgramRepository(db *sql.DB) ProgramRepository {
	return &programRepository{db}
}

func (r *programRepository) GetProgramsByIDs(ctx context.Context, ids []int) ([]entity.Program, error) {
	if len(ids) == 0 {
		return []entity.Program{}, nil
	}

	placeholders := make([]string, 0, len(ids))
	args := make([]interface{}, 0, len(ids))
	for i, id := range ids {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		args = append(args, id)
	}

	query := fmt.Sprintf(`SELECT id, name, description, phone_number FROM programs WHERE id IN (%s)`, strings.Join(placeholders, ","))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var programs []entity.Program
	for rows.Next() {
		var p entity.Program
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.PhoneNumber); err != nil {
			return nil, err
		}
		programs = append(programs, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return programs, nil
}

func (r *programRepository) CreateProgram(ctx context.Context, dto entity.CreateProgramDTO) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var programID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO programs(name, description, phone_number)
		 VALUES ($1,$2,$3)
		 RETURNING id`,
		dto.Name, dto.Description, dto.PhoneNumber,
	).Scan(&programID)

	if err != nil {
		return 0, err
	}

	for _, coreID := range dto.CoreIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO program_core_tags(program_id, core_id)
			 VALUES ($1,$2)`,
			programID, coreID,
		); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return programID, nil
}
