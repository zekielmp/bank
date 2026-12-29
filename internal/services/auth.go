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

func Context() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return ctx
}

func (s *AuthService) CreateUser(user *models.User) error {
	ctx := Context()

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

func (s *AuthService) GetUser(email string) (*models.User, error) {
	ctx := Context()

	query := `
	select id, first_name, last_name, password, 
	phone, email, created_at, updated_at 
	from users where email = $1;`

	var user models.User

	rows := s.db.QueryRowContext(ctx, query, email)
	if err := rows.Scan(
		&user.ID,
		&user.FirstName,
		&user.FirstName,
		&user.LastName,
		&user.Password,
		&user.Phone,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) RefreshToken(token string) (string, error) {
	// Implement the logic for refreshing a JWT token using a refresh token
	return "", nil
}
