package repositories

import (
	"database/sql"
	"rayaw-api/internal/models"
)

type AuthRepository interface {
	AddUser(user *models.User) (int, error)
	GetUserByEmail(email string) (*models.User, error)
	GetUSerById(userId int) (*models.User, error)
	UpdateUser(id int, newUser *models.User) error
	DeleteUser(id int) error
}

type ImplAuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) AuthRepository {
	return &ImplAuthRepository{db: db}
}

func (ar *ImplAuthRepository) AddUser(user *models.User) (int, error) {
	query := `INSERT INTO users (first_name, last_name, email, phone_number, user_password) 
	VALUES ($1, $2, $3, $4, $5) RETURNING id`

	var userID int
	err := ar.db.QueryRow(query, user.First_name, user.Last_name, user.Email, user.Phone_number, user.User_password).Scan(&userID)
	return userID, err
}

func (ar *ImplAuthRepository) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT * FROM users WHERE email=$1`
	var user models.User
	err := ar.db.QueryRow(query, email).Scan(&user.Id, &user.First_name, &user.Last_name, &user.Email, &user.Phone_number, &user.User_password, &user.Created_at, &user.Verified)
	return &user, err
}

func (ar *ImplAuthRepository) UpdateUser(id int, newUser *models.User) error {
	query := `UPDATE users
	SET first_name=$1, last_name=$2, email=$3, phone_number=$4, user_password=$5, verified=$6
	WHERE id=$7
	`
	_, err := ar.db.Exec(query, newUser.First_name, newUser.Last_name, newUser.Email, newUser.Phone_number, newUser.User_password, newUser.Verified, id)
	return err
}

func (ar *ImplAuthRepository) GetUSerById(userId int) (*models.User, error) {
	query := `SELECT * FROM users WHERE id=$1`
	var user models.User
	err := ar.db.QueryRow(query, userId).Scan(&user.Id, &user.First_name, &user.Last_name, &user.Email, &user.Phone_number, &user.User_password, &user.Created_at, &user.Verified)
	return &user, err
}

func (ar *ImplAuthRepository) DeleteUser(id int) error {
	query := `DELETE FROM users 
	WHERE id=$1;
	`
	_, err := ar.db.Exec(query, id)
	return err
}
