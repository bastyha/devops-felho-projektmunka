package models

import "github.com/gofrs/uuid/v5"

type User struct {
	Id       *uuid.UUID
	Name     string
	Password string
	Admin    bool
	Image    []byte
	Email    string
}

func (u User) ToDto() UserDTO {
	 return UserDTO{
	 	u.Id,
		u.Name,
		u.Admin,
		u.Image,
		u.Email,
	 }
}

type UserDTO struct {
	Id    *uuid.UUID
	Name  string
	Admin bool
	Image []byte
	Email string
}
