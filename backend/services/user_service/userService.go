package user_service

import (
	"gardener_social_media/models"
	"gardener_social_media/models/users"

	"github.com/gofrs/uuid/v5"
	"golang.org/x/crypto/bcrypt"
)

func GetUserById(id *uuid.UUID) (models.User, error) {
	return users.ReadOne(id)
}

func GetUserByEmail(email string) (models.User, error) {
	return users.ReadOneByEmail(email)
}

func CreateUser(partialUser models.User) (models.User, error) {
	newPassword, err := bcrypt.GenerateFromPassword(
		[]byte(partialUser.Password),
		14,
	)
	if err != nil {
		return models.User{}, err
	}
	partialUser.Password = string(newPassword)
	return users.Create(partialUser)
}

func GetUsersForForum(id *uuid.UUID) (map[string]models.UserDTO, error) {
	users, err := users.ReadAllForForum(id)
	if err != nil {
		return nil, err
	}
	res := make(map[string]models.UserDTO)
	for _, user := range users {
		res[user.Id.String()] = user.ToDto()

	}
	return res, nil
}

func Update(user models.User, skipHashing bool) (models.User, error) {
	if !skipHashing {
		newPassword, err := bcrypt.GenerateFromPassword(
			[]byte(user.Password),
			14,
		)
		if err != nil {
			return models.User{}, err
		}
		user.Password = string(newPassword)
	}
	return users.Update(user)
}
