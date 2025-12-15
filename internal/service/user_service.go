package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/user/go-backend-task/internal/models"
	"github.com/user/go-backend-task/internal/repository"
)

type UserService struct {
	repo *repository.Queries
}

func NewUserService(repo *repository.Queries) *UserService {
	return &UserService{repo: repo}
}

func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}

func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	parsedDob, _ := time.Parse("2006-01-02", req.Dob)
	
	pgDate := pgtype.Date{
		Time:  parsedDob,
		Valid: true,
	}

	user, err := s.repo.CreateUser(ctx, repository.CreateUserParams{
		Name: req.Name,
		Dob:  pgDate,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   int(user.ID),
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  CalculateAge(user.Dob.Time),
	}, nil
}

func (s *UserService) GetUser(ctx context.Context, id int) (models.UserResponse, error) {
	user, err := s.repo.GetUser(ctx, int32(id))
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   int(user.ID),
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  CalculateAge(user.Dob.Time),
	}, nil
}

func (s *UserService) ListUsers(ctx context.Context, page, limit int) ([]models.UserResponse, error) {
	offset := (page - 1) * limit
	users, err := s.repo.ListUsers(ctx, repository.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	var response []models.UserResponse
	for _, u := range users {
		response = append(response, models.UserResponse{
			ID:   int(u.ID),
			Name: u.Name,
			Dob:  u.Dob.Time.Format("2006-01-02"),
			Age:  CalculateAge(u.Dob.Time),
		})
	}
	return response, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id int, req models.UpdateUserRequest) (models.UserResponse, error) {
	parsedDob, _ := time.Parse("2006-01-02", req.Dob)
	
	pgDate := pgtype.Date{
		Time:  parsedDob,
		Valid: true,
	}

	user, err := s.repo.UpdateUser(ctx, repository.UpdateUserParams{
		ID:   int32(id),
		Name: req.Name,
		Dob:  pgDate,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   int(user.ID),
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  CalculateAge(user.Dob.Time),
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	return s.repo.DeleteUser(ctx, int32(id))
}
