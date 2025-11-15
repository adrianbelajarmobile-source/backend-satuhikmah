package repository

import (
	"context"
	"database/sql"

	"github.com/lib/pq" // ← WAJIB untuk pq.Array
	"satuhikmah-backend/internal/entity"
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
		coresRows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description)
		cores = append(cores, c)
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
		questionRows.Scan(&q.ID, &q.CoreID, &q.Text, &q.Position, &q.IsNegasi)
		questions = append(questions, q)
	}

	return questions, cores, nil
}

func (r *questionRepository) GetByIDs(ctx context.Context, ids []int) ([]entity.Question, error) {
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

	return questions, nil
}
