package services

import (
	"context"
	"database/sql"
	"time"

	"github.com/zekielmp/bank/internal/models"
)

type AuthService struct {
	// Add any dependencies or configurations needed for the AuthService
	db *sql.DB
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{
		db: db,
	}
}

func (s *AuthService) CreateUser(user *models.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := ` insert into users
	 (email,password,first_name, last_name,phone)
	 values ($1, $2, $3, $4, $5)
	 returning id`

	rows := s.db.QueryRowContext(ctx, query, user.Email, user.Password, user.FirstName, user.LastName, user.Phone)
	if err := rows.Scan(&user.ID); err != nil {
		return err
	}

	return nil
}

func (s *AuthService) GetUser(email, password string) (string, error) {

	return "", nil
}

func (s *AuthService) RefreshToken(token string) (string, error) {
	// Implement the logic for refreshing a JWT token using a refresh token
	return "", nil
}
