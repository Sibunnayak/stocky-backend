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

func GetUserByID(id int64) (*model.User, error) {
	var user model.User
	if err := db.DB.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUser(user *model.User) error {
	return db.DB.Save(user).Error
}

func DeleteUser(id int64) error {
	res := db.DB.Delete(&model.User{}, "id = ?", id)
	if res.RowsAffected == 0 {
		return errors.New("user not found")
	}
	return res.Error
}

// Fetch single user by ID, email or mobile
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

// Fetch all users
func GetAllUsers() ([]model.User, error) {
	var users []model.User
	if err := db.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}