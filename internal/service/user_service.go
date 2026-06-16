package service

import (
	"context"
	"time"

	"github.com/shivam-js/ainyx-go-user-api/internal/models"
	"github.com/shivam-js/ainyx-go-user-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(
	repo *repository.UserRepository,
) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(
	ctx context.Context,
	user models.User,
) (models.User, error) {
	return s.repo.CreateUser(ctx, user)
}

func (s *UserService) GetUserByID(
	ctx context.Context,
	id int,
) (models.UserResponse, error) {

	user, err := s.repo.GetUserByID(
		ctx,
		id,
	)

	if err != nil {
		return models.UserResponse{}, err
	}

	response := models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format("2006-01-02"),
		Age:  calculateAge(user.DOB),
	}

	return response, nil
}

func calculateAge(dob time.Time) int {

	now := time.Now()

	age := now.Year() - dob.Year()

	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age
}