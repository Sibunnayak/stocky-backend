package service

import (
	"errors"
	"os"
	"time"

	"github.com/Sibunnayak/stocky-assignment/internal/data"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/model"
	"github.com/golang-jwt/jwt/v5"
	"strconv"
)

// Register a new user
func RegisterUser(name, email, mobile, password string) (*model.User, error) {
	// check if email exists
	existing, _ := data.GetUserByEmail(email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	// hash password
	hash, err := helper.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// generate snowflake ID
	userID := helper.GenerateID()

	user := &model.User{
		ID:           userID,
		Name:         name,
		Email:        email,
		MobileNumber: mobile,
		PasswordHash: hash,
		Role:         "user",
	}

	err = data.CreateUser(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Login validates email + password, returns JWT token
func LoginUser(email, password string) (string, error) {
	user, err := data.GetUserByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !helper.CheckPassword(password, user.PasswordHash) {
		return "", errors.New("invalid credentials")
	}

	// get expiry duration from .env (in hours)
	expHoursStr := os.Getenv("JWT_EXP_HOURS")
	if expHoursStr == "" {
		expHoursStr = "24" // default 24 hours
	}
	expHours, err := strconv.Atoi(expHoursStr)
	if err != nil {
		expHours = 24
	}

	exp := time.Now().Add(time.Duration(expHours) * time.Hour)

	// generate JWT
	secret := os.Getenv("JWT_SECRET")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     exp.Unix(),
	})

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GetUserService fetches a user by id/email/mobile query parameter
func GetUserService(queryParams map[string]string) (*model.User, error) {
	var id *int64
	var email, mobile *string

	if val, ok := queryParams["id"]; ok && val != "" {
		parsedID, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return nil, errors.New("invalid id parameter")
		}
		id = &parsedID
	}

	if val, ok := queryParams["email"]; ok && val != "" {
		email = &val
	}

	if val, ok := queryParams["mobile"]; ok && val != "" {
		mobile = &val
	}

	if id == nil && email == nil && mobile == nil {
		return nil, errors.New("at least one query parameter is required: id, email, or mobile")
	}

	return data.GetUser(id, email, mobile)
}

// ListUsersService fetches all users
func ListUsersService() ([]model.User, error) {
	return data.GetAllUsers()
}
