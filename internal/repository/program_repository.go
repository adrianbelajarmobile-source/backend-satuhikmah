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

	// Buat query dengan placeholder ($1,$2,...)
	placeholders := []string{}
	args := []interface{}{}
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
	return programs, nil
}

func (r *programRepository) CreateProgram(ctx context.Context, dto entity.CreateProgramDTO) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}

	// Insert ke table programs
	var programID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO programs(name, description, phone_number)
		 VALUES ($1,$2,$3)
		 RETURNING id`,
		dto.Name, dto.Description, dto.PhoneNumber,
	).Scan(&programID)

	if err != nil {
		tx.Rollback()
		return 0, err
	}

	// Insert Core Tags
	for _, coreID := range dto.CoreIDs {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO program_core_tags(program_id, core_id)
			 VALUES ($1,$2)`,
			programID, coreID,
		)
		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	tx.Commit()
	return programID, nil
}
