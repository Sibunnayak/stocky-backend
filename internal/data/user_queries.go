package data

import (
	"errors"

	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/model"
)

func CreateUser(user *model.User) error {
	return db.DB.Create(user).Error
}

func GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := db.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUser(id *int64, email, mobile *string) (*model.User, error) {
	var user model.User
	query := db.DB.Model(&model.User{})
	if id != nil {
		query = query.Where("id = ?", *id)
	} else if email != nil {
		query = query.Where("email = ?", *email)
	} else if mobile != nil {
		query = query.Where("mobile_number = ?", *mobile)
	} else {
		return nil, errors.New("at least one query parameter is required: id, email, or mobile")
	}

	if err := query.First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func GetAllUsers() ([]model.User, error) {
	var users []model.User
	if err := db.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}