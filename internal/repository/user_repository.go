package repository

import (
	"context"
	"database/sql"
	"satuhikmah-backend/internal/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user entity.User) (int, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByID(ctx context.Context, id int) (*entity.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *userRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(ctx context.Context, user entity.User) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (name, email, phone_number, gender)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		user.Name, user.Email, user.PhoneNumber, user.Gender,
	).Scan(&id)

	return id, err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, phone_number, gender
		 FROM users WHERE email = $1`, email,
	)

	var u entity.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PhoneNumber, &u.Gender)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*entity.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, phone_number, gender
		 FROM users WHERE id = $1`, id,
	)

	var u entity.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PhoneNumber, &u.Gender)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &u, nil
}
