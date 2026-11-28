package services

import (
	"errors"
	"fmt"
	"rayaw-api/internal/models"
	"rayaw-api/internal/repositories"
	"rayaw-api/utils"
)

type AuthService struct {
	authRepo repositories.AuthRepository
}

func NewAuthService(authRepo repositories.AuthRepository) *AuthService {
	return &AuthService{authRepo: authRepo}
}

func (as *AuthService) Register(signUpRequest *models.SignUpRequest) (int, error) {
	var newUser models.User
	//change the user data into database ready model
	newUser.First_name = signUpRequest.First_name
	newUser.Last_name = signUpRequest.Last_name
	newUser.Email = signUpRequest.Email
	newUser.Phone_number = signUpRequest.Phone_number
	newUser.User_password = signUpRequest.User_password

	//hash password
	hashedPassword, err := utils.Hash(newUser.User_password)
	if err != nil {
		return -1, err
	}
	newUser.User_password = hashedPassword

	//hash password
	hashedPassword, err := utils.Hash(newUser.User_password)
	if err != nil {
		return -1, err
	}
	newUser.User_password = hashedPassword

	//check if user already exits
	result, err := as.authRepo.GetUserByEmail(newUser.Email)

	//check if verified
	if result != nil {
		fmt.Println("starting verified")
		fmt.Println("user: ", *result)
		if result.Verified == false {
			err := as.DeleteUser(result.Id)
			if err != nil {
				return -1, err
			}
			fmt.Println("user deleted")
		} else {
			return result.Id, errors.New("user already exists")
		}
	}

	newUserId, err := as.authRepo.AddUser(&newUser)
	return newUserId, err
}

func (as *AuthService) Login(loginRequest *models.LoginRequest) (*models.User, error) {
	// check if user exists
	user, err := as.authRepo.GetUserByEmail(loginRequest.Email)

	if err != nil {
		return nil, errors.New("user does not exist")
	}

	err = utils.CheckHash(user.User_password, loginRequest.User_password)
	if err != nil {
		return nil, errors.New("wrong password")
	}

	return user, nil
}

func (as *AuthService) GetUserByEmail(email string) (*models.User, error) {
	return as.authRepo.GetUserByEmail(email)
}

func (as *AuthService) GetUserById(userId int) (*models.User, error) {
	return as.authRepo.GetUSerById(userId)
}

func (as *AuthService) UpadateUser(id int, user *models.User) error {
	return as.authRepo.UpdateUser(id, user)
}

func (as *AuthService) DeleteUser(id int) error {
	return as.authRepo.DeleteUser(id)
}
