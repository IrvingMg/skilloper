package services

import (
	"errors"

	"gorm.io/gorm"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

// UserService holds admin operations on users.
type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) List() ([]models.UserResponse, error) {
	var users []models.User
	if err := s.db.Order("username").Find(&users).Error; err != nil {
		return nil, apperrors.NewDatabaseError("FETCH_USERS_FAILED", "failed to fetch users", err)
	}
	result := make([]models.UserResponse, 0, len(users))
	for _, u := range users {
		result = append(result, models.NewUserResponse(u))
	}
	return result, nil
}

func (s *UserService) Update(id uint, req models.UpdateUserRequest) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, apperrors.NewDatabaseError("USER_LOOKUP_FAILED", "failed to lookup user", err)
	}
	if req.Plan != nil {
		if !models.ValidPlan(*req.Plan) {
			return nil, apperrors.ErrInvalidPlan
		}
		if err := s.db.Model(&user).Update("plan", *req.Plan).Error; err != nil {
			return nil, apperrors.NewDatabaseError("UPDATE_USER_FAILED", "failed to update user", err)
		}
	}
	response := models.NewUserResponse(user)
	return &response, nil
}
