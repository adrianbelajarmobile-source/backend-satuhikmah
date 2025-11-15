package usecase

import (
	"context"
	"errors"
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

func (u *userUsecase) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
    return u.repo.GetByEmail(ctx, email)
}


func NewUserUsecase(r repository.UserRepository) *userUsecase {
	return &userUsecase{r}
}

func (u *userUsecase) Register(ctx context.Context, user entity.User) (int, error) {
	// Check if email already exists
	exists, _ := u.repo.GetByEmail(ctx, user.Email)
	if exists != nil {
		return 0, errors.New("email already registered")
	}

	return u.repo.Create(ctx, user)
}

func (u *userUsecase) GetUser(ctx context.Context, id int) (*entity.User, error) {
	return u.repo.GetByID(ctx, id)
}


