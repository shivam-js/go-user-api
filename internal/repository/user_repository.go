package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/shivam-js/ainyx-go-user-api/internal/models"
)

type UserRepository struct {
	DB *pgx.Conn
}

func NewUserRepository(db *pgx.Conn) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) CreateUser(
	ctx context.Context,
	user models.User,
) (models.User, error) {

	query := `
		INSERT INTO users (name, dob)
		VALUES ($1, $2)
		RETURNING id, name, dob
	`

	err := r.DB.QueryRow(
		ctx,
		query,
		user.Name,
		user.DOB,
	).Scan(
		&user.ID,
		&user.Name,
		&user.DOB,
	)

	return user, err
}

func (r *UserRepository) GetUserByID(
	ctx context.Context,
	id int,
) (models.User, error) {

	query := `
		SELECT id, name, dob
		FROM users
		WHERE id = $1
	`

	var user models.User

	err := r.DB.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.DOB,
	)

	return user, err
}