package users

import (
	"gardener_social_media/models"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func SetDb(_db *sqlx.DB) {
	db = _db
}

func Create(user models.User) (models.User, error) {
	var resultUser models.User
	err := db.Get(&resultUser, `INSERT INTO 
		users(
			Name,
			Password,
			Admin,
			Image,
			Email
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5
		) RETURNING *;`,
		user.Name,
		user.Password,
		user.Admin,
		user.Image,
		user.Email,
	)
	return resultUser, err
}

func ReadAll() ([]models.User, error) {
	users := []models.User{}
	err := db.Select(&users, "SELECT * FROM users;")
	return users, err
}

func ReadOne(id *uuid.UUID) (models.User, error) {
	user := models.User{}
	err := db.Get(&user, "SELECT * FROM users WHERE Id = $1;", id)
	return user, err
}

func ReadOneByEmail(email string) (models.User, error) {
	user := models.User{}
	err := db.Get(&user, "SELECT * FROM users WHERE Email = $1;", email)
	return user, err
}

func ReadAllForForum(id *uuid.UUID) ([]models.User, error) {
	users := []models.User{}
	err := db.Select(&users, `
	SELECT DISTINCT * FROM users
	WHERE Id IN (
		SELECT UserId FROM posts
		WHERE ForumId = $1
	);
	`, id)
	return users, err
}

func Update(user models.User) (models.User, error) {
	res := models.User{}
	err := db.Get(&res, `
	UPDATE users
	SET 
		Name = $1,
		Password = $2,
		Image = $3,
		Email = $4
	WHERE Id = $5
	RETURNING * ;
	`,
		user.Name,
		user.Password,
		user.Image,
		user.Email,
		user.Id,
	)
	return res, err
}

func Delete(id *uuid.UUID) error {
	_, err := db.Exec(`
	DELETE FROM users
	WHERE Id = $1
	`, id)
	return err
}
