package repository

import (
	"context"
	"database/sql"
	"satuhikmah-backend/internal/entity"

	"github.com/lib/pq"
)

type QuestionRepository interface {
	GetAllQuestions(ctx context.Context) ([]entity.Question, []entity.Core, error)
	GetByIDs(ctx context.Context, ids []int) ([]entity.Question, error)
}

type questionRepository struct {
	db *sql.DB
}

func NewQuestionRepository(db *sql.DB) QuestionRepository {
	return &questionRepository{db}
}

func (r *questionRepository) GetAllQuestions(ctx context.Context) ([]entity.Question, []entity.Core, error) {
	coresRows, err := r.db.QueryContext(ctx,
		"SELECT id, name, slug, description FROM cores ORDER BY id")
	if err != nil {
		return nil, nil, err
	}
	defer coresRows.Close()

	var cores []entity.Core
	for coresRows.Next() {
		var c entity.Core
		if err := coresRows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description); err != nil {
			return nil, nil, err
		}
		cores = append(cores, c)
	}
	if err := coresRows.Err(); err != nil {
		return nil, nil, err
	}

	questionRows, err := r.db.QueryContext(ctx,
		`SELECT id, core_id, text, position, isnegasi
		 FROM questions ORDER BY core_id, position`)
	if err != nil {
		return nil, nil, err
	}
	defer questionRows.Close()

	var questions []entity.Question
	for questionRows.Next() {
		var q entity.Question
		if err := questionRows.Scan(&q.ID, &q.CoreID, &q.Text, &q.Position, &q.IsNegasi); err != nil {
			return nil, nil, err
		}
		questions = append(questions, q)
	}
	if err := questionRows.Err(); err != nil {
		return nil, nil, err
	}

	return questions, cores, nil
}

func (r *questionRepository) GetByIDs(ctx context.Context, ids []int) ([]entity.Question, error) {
	if len(ids) == 0 {
		return []entity.Question{}, nil
	}

	query := `
        SELECT id, core_id, text, position, isnegasi
        FROM questions 
        WHERE id = ANY($1)
        ORDER BY core_id, position
    `
	rows, err := r.db.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var questions []entity.Question
	for rows.Next() {
		var q entity.Question
		if err := rows.Scan(&q.ID, &q.CoreID, &q.Text, &q.Position, &q.IsNegasi); err != nil {
			return nil, err
		}
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return questions, nil
}
