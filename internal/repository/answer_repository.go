package repository

import (
	"context"
	"database/sql"
	"satuhikmah-backend/internal/entity"
)

type AnswerRepository interface {
	SaveAnswers(ctx context.Context, answers []entity.Answer) error
}

type answerRepository struct {
	db *sql.DB
}

func NewAnswerRepository(db *sql.DB) *answerRepository {
	return &answerRepository{db}
}

func (r *answerRepository) SaveAnswers(ctx context.Context, answers []entity.Answer) error {
	if len(answers) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO answers (user_id, question_id, score) VALUES ($1,$2,$3)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, a := range answers {
		if _, err := stmt.ExecContext(ctx, a.UserID, a.QuestionID, a.Score); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}
