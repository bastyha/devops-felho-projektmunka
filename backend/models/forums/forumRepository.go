package forums

import (
	"gardener_social_media/models"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func SetDb(_db *sqlx.DB) {
	db = _db
}

func Create(data models.Forum) (models.Forum, error) {
	var resultForum models.Forum
	err := db.Get(&resultForum, `INSERT INTO 
		forums(
			Name,
			Owner,
			Category
		)
		VALUES (
			$1,
			$2,
			$3
		) RETURNING *;`,
		data.Name,
		data.Owner,
		data.Category,
	)
	return resultForum, err
}

func ReadAll() ([]models.Forum, error) {
	forums := []models.Forum{}
	err := db.Select(&forums, "SELECT * FROM forums;")
	return forums, err
}

func ReadAllOwnedByUser(userId *uuid.UUID) ([]models.Forum, error) {
	forums := []models.Forum{}
	err := db.Select(&forums, `
			SELECT Id, Name, Owner, Category from forums,
				(SELECT ForumId, max(postdate) as datumok
				FROM posts 
				WHERE ForumId IS NOT NULL 
				GROUP BY ForumId
				ORDER BY datumok desc)
			WHERE Id = ForumId
			AND Owner = $1
		`,
		userId,
	)
	return forums, err
}

func ReadAllContributedByUser(userId *uuid.UUID) ([]models.Forum, error) {
	forums := []models.Forum{}
	err := db.Select(&forums, `
	SELECT Id, Name, Owner, Category from forums,
		(
			SELECT ForumId, max(postdate) as datumok
			FROM posts 
			WHERE ForumId IS NOT NULL 
			GROUP BY ForumId
			ORDER BY datumok desc
		) as ordered,
		(
			SELECT ForumId 
			FROM posts
			WHERE ForumId IS NOT NULL
			AND UserId = $1
			GROUP BY ForumId
		) as contributed
		WHERE Id = ordered.ForumId 
		AND ordered.ForumId = contributed.ForumId
		AND Owner <> $1
		ORDER BY datumok desc
		
	`, userId)

	return forums, err
}

func ReadOne(id *uuid.UUID) (models.Forum, error) {
	forum := models.Forum{}
	err := db.Get(&forum, "SELECT * FROM forums WHERE Id = $1;", id)
	return forum, err
}

func Update(forum models.Forum) (models.Forum, error) {
	res := models.Forum{}
	err := db.Get(&res,`
	UPDATE forums
	SET 
		Name = $1,
		Category = $2
	WHERE Id = $3
	AND Owner = $4
	RETURNING *;
	`,
	forum.Name,
	forum.Category,
	forum.Id,
	forum.Owner,
	)
	return res, err
}

func Delete(id *uuid.UUID) error {
	_, err := db.Exec(`
	DELETE FROM forums
	WHERE Id = $1
	`, id)
	return err
}

func ReadAllWithUser()([]models.ForumDTO, error){
	rows, err := db.Queryx(`
		SELECT 
			forums.Id,
			forums.Name,
			forums.Owner,
			forums.Category,
			users.Id,
			users.Name,
			users.Admin,
			users.Image,
			users.Email
		from forums, users,
			(SELECT ForumId, max(postdate) as datumok
			FROM posts 
			WHERE ForumId IS NOT NULL 
			GROUP BY ForumId
			ORDER BY datumok desc)
		WHERE forums.Id = ForumId AND Owner = users.id
		ORDER BY datumok desc
		`)
		if err != nil {
			return nil, err
		}
		return scanForumDTO(rows)
}

func scanForumDTO(rows *sqlx.Rows) ([]models.ForumDTO, error) {
	res := []models.ForumDTO{}
	for rows.Next() {
		row := models.ForumDTO{}
		err := rows.Scan(
			&row.ForumDetails.Id,
			&row.ForumDetails.Name,
			&row.ForumDetails.Owner,
			&row.ForumDetails.Category,
			&row.Owner.Id,
			&row.Owner.Name,
			&row.Owner.Admin,
			&row.Owner.Image,
			&row.Owner.Email,
		)
		if err != nil {
			return res, err
		}
		res = append(res, row)
	}
	return res, nil
}

