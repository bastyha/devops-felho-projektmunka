package posts

import (
	"gardener_social_media/models"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func SetDb(_db *sqlx.DB) {
	db = _db
}

func Create(post models.Post) error {
	_, err := db.Exec(`
		INSERT INTO posts(
			UserId,
			TextContent,
			ImageContent,
			PostDate,
			ForumId,
			DiaryId)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6
		);`,
		post.UserId,
		post.TextContent,
		post.ImageContent,
		post.PostDate,
		post.ForumId,
		post.DiaryId,
	)

	return err
}

func ReadAllWithForumId(id *uuid.UUID) ([]models.Post, error) {
	posts := []models.Post{}
	err := db.Select(
		&posts,
		"SELECT * FROM posts WHERE ForumId = $1 ORDER BY PostDate DESC;",
		id)
	return posts, err
}

func ReadAllWithDiaryId(id *uuid.UUID) ([]models.Post, error) {
	posts := []models.Post{}
	err := db.Select(
		&posts,
		"SELECT * FROM posts WHERE DiaryId = $1 ORDER BY PostDate DESC;",
		id)
	return posts, err
}

func ReadSolutionForForum(id *uuid.UUID) (models.Post, error) {
	posts := models.Post{}
	err := db.Get(
		&posts,
		"SELECT * FROM posts WHERE ForumId = $1 AND Solution = 'true';",
		id)
	return posts, err
}

func ReadOne(id *uuid.UUID) (models.Post, error) {
	post := models.Post{}
	err := db.Get(&post, "SELECT * FROM posts WHERE Id = $1;", id)
	return post, err
}

func Update(post models.Post) error {
	_, err := db.Exec(`
	UPDATE posts
	SET 
		Solution = $1,
		TextContent = $2,
		ImageContent = $3
	WHERE Id = $4
	`,
		post.Solution,
		post.TextContent,
		post.ImageContent,
		post.Id,
	)
	return err
}

func Delete(id *uuid.UUID) (models.Post, error) {
	post := models.Post{}
	err := db.Get(&post,`
	DELETE FROM posts
	WHERE Id = $1
	RETURNING *
	`, id)
	return post, err
}

func ReadAll() ([]models.PostDTO, error) {
	rows, err := db.Queryx(`
		SELECT 
			posts.Id,
			posts.UserId,
			posts.TextContent,
			posts.ImageContent,
			posts.PostDate,
			posts.Solution,
			posts.ForumId,
			posts.DiaryId,
			users.Id, users.Name, users.Admin, users.Image, users.Email
		FROM posts LEFT JOIN users ON posts.UserId = users.Id
		ORDER BY PostDate
		`)
	if err != nil {
		return nil, err
	}
	return scanPostDTO(rows)
}

func scanPostDTO(rows *sqlx.Rows) ([]models.PostDTO, error) {
	res := []models.PostDTO{}
	for rows.Next() {
		row := models.PostDTO{}
		err := rows.Scan(
			&row.Post.Id,
			&row.Post.UserId,
			&row.Post.TextContent,
			&row.Post.ImageContent,
			&row.Post.PostDate,
			&row.Post.Solution,
			&row.Post.ForumId,
			&row.Post.DiaryId,
			&row.User.Id,
			&row.User.Name,
			&row.User.Admin,
			&row.User.Image,
			&row.User.Email,
		)
		if err != nil {
			return res, err
		}
		res = append(res, row)
	}
	return res, nil
}
