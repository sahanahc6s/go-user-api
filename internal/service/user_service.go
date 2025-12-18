package service

import (
	"context"
	"time"

	"github.com/sahanahc6s/go-user-api/internal/models"
	"github.com/sahanahc6s/go-user-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(
	ctx context.Context,
	name string,
	dob time.Time,
) (*models.UserResponse, error) {

	user, err := s.repo.CreateUser(ctx, name, dob)
	if err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:   int64(user.ID), // convert for API response
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *UserService) GetUserByID(
	ctx context.Context,
	id int32,
) (*models.UserResponse, error) {

	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:   int64(user.ID), // convert for API response
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
		Age:  models.CalculateAge(user.Dob),
	}, nil
}

func (s *UserService) UpdateUser(
	ctx context.Context,
	id int32,
	name string,
	dob time.Time,
) (*models.UserResponse, error) {

	user, err := s.repo.UpdateUser(ctx, id, name, dob)
	if err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:   int64(user.ID), // convert for API response
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *UserService) DeleteUser(
	ctx context.Context,
	id int32,
) error {
	return s.repo.DeleteUser(ctx, id)
}

func (s *UserService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	response := make([]models.UserResponse, 0, len(users))
	for _, user := range users {
		response = append(response, models.UserResponse{
			ID:   int64(user.ID), // convert for API response
			Name: user.Name,
			Dob:  user.Dob.Format("2006-01-02"),
			Age:  models.CalculateAge(user.Dob),
		})
	}
	return response, nil
}
