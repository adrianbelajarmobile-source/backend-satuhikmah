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

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`INSERT INTO answers (user_id, question_id, score) VALUES ($1,$2,$3)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, a := range answers {
		_, err := stmt.Exec(a.UserID, a.QuestionID, a.Score)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}


