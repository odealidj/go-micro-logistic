package usecase

import (
	"context"
	"errors"
	"go-micro-logistic/internal/user/domain"
	"go-micro-logistic/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	repo domain.UserRepository
}

func NewUserUseCase(repo domain.UserRepository) domain.UserUseCase {
	return &userUseCase{repo: repo}
}

func (u *userUseCase) Register(ctx context.Context, name, email, password, role string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         role,
	}

	return u.repo.Create(user)
}

func (u *userUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.repo.GetByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return jwt.GenerateToken(user.ID, user.Role)
}

func (u *userUseCase) ValidateToken(ctx context.Context, token string) (bool, string, string, error) {
	claims, err := jwt.ValidateToken(token)
	if err != nil {
		return false, "", "", err
	}

	user, err := u.repo.GetByID(claims.UserID)
	if err != nil || user == nil {
		return false, "", "", errors.New("user not found")
	}

	return true, user.ID, user.Role, nil
}
