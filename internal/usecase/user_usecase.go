package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/repository"
)

type UserUsecase interface {
	Register(ctx context.Context, user entity.User) (int, error)
	GetUser(ctx context.Context, id int) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
}

type userUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(r repository.UserRepository) *userUsecase {
	return &userUsecase{r}
}

func (u *userUsecase) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		log.Println("userUsecase.GetByEmail: repo error:", err)
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return user, nil
}

func (u *userUsecase) Register(ctx context.Context, user entity.User) (int, error) {
	exists, err := u.repo.GetByEmail(ctx, user.Email)
	if err != nil {
		log.Println("userUsecase.Register: GetByEmail error:", err)
		return 0, fmt.Errorf("failed checking existing user: %w", err)
	}
	if exists != nil {
		return 0, errors.New("email already registered")
	}

	id, err := u.repo.Create(ctx, user)
	if err != nil {
		log.Println("userUsecase.Register: Create error:", err)
		return 0, fmt.Errorf("failed to create user: %w", err)
	}
	return id, nil
}


func (u *userUsecase) GetUser(ctx context.Context, id int) (*entity.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	user, err := u.repo.GetByID(ctx, id)
	if err != nil {
		log.Println("userUsecase.GetUser: repo.GetByID error:", err)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}
