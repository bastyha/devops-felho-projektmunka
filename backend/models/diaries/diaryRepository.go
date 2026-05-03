package diaries

import (
	"gardener_social_media/models"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func SetDb(_db *sqlx.DB) {
	db = _db
}

func Create(diary models.Diary) (*uuid.UUID, error) {
	id := uuid.UUID{}
	err := db.Get(&id, `
	INSERT INTO diaries(userId, Name, Priv)
		VALUES($1, $2, $3)
		RETURNING id;
	`,
		diary.UserId,
		diary.Name,
		diary.Priv,
	)
	return &id, err
}

func ReadOne(id *uuid.UUID) (models.Diary, error) {
	diary := models.Diary{}
	err := db.Get(&diary, `
	SELECT * FROM diaries
	WHERE id = $1;		
	`, id)
	return diary, err
}

func ReadAllForUser(userId *uuid.UUID) ([]models.Diary, error) {
	diaries := []models.Diary{}
	err := db.Select(
		&diaries,
		`SELECT Id, UserId, Name, Priv
			FROM diaries,
				(SELECT diaryid, max(postdate) as datumok
				FROM posts 
				WHERE diaryid IS NOT NULL 
				GROUP BY diaryid
				ORDER BY datumok desc
				)
			WHERE id = diaryid
			AND UserId = $1;`,
		userId,
	)
	return diaries, err
}

func ReadAll() ([]models.Diary, error) {
	diaries := []models.Diary{}
	err := db.Select(
		&diaries,
		`SELECT Id, UserId, Name, Priv
			FROM diaries,
				(SELECT diaryid, max(postdate) as datumok
				FROM posts 
				WHERE diaryid IS NOT NULL 
				GROUP BY diaryid
				ORDER BY datumok desc)
			WHERE id = diaryid
			ORDER BY datumok desc`,
	)
	return diaries, err
}

func ReadAllWithUser() ([]models.DiaryWithUser, error) {
	rows, err := db.Queryx(
			`SELECT 
				diaries.Id,
				diaries.UserId,
				diaries.Name,
				diaries.Priv,
				users.Id,
				users.Name,
				users.Admin,
				users.Image,
				users.Email
			FROM diaries, users,
				(SELECT diaryid, max(postdate) as datumok
				FROM posts 
				WHERE diaryid IS NOT NULL 
				GROUP BY diaryid
				ORDER BY datumok desc)
			WHERE diaries.id = diaryid AND userId = users.Id
			ORDER BY datumok desc`,
	)
	if err != nil {
		return nil, err
	}
	return scanDiaryWithUser(rows)
}

func Update(diary models.Diary) (models.Diary, error) {
	res := models.Diary{}
	tx, err := db.Beginx()
	if err != nil {
		return models.Diary{}, err
	}
	defer tx.Rollback()
	if diary.Priv{
		_,err:= tx.Exec("DELETE FROM challengers WHERE DiaryId = $1", diary.Id)
		if err != nil {
			return models.Diary{}, err
		}
	}

	err = tx.Get(&res, `
		UPDATE diaries
		SET 
			Name = $1,
			Priv = $2
		WHERE Id = $3
		AND UserId = $4
		RETURNING *;`,
		diary.Name,
		diary.Priv,
		diary.Id,
		diary.UserId,
	)
	if err != nil {
		return models.Diary{}, err
	}
	err = tx.Commit()
	return res, err
}

func Delete(id *uuid.UUID, userId *uuid.UUID) error {
	_, err := db.Exec(`
		DELETE FROM diaries
		WHERE Id = $1
		AND UserId = $2;
	`, id, userId)
	return err
}

func scanDiaryWithUser(rows *sqlx.Rows) ([]models.DiaryWithUser, error) {
	res := []models.DiaryWithUser{}
	for rows.Next() {
		row := models.DiaryWithUser{}
		err := rows.Scan(
			&row.DiaryDetails.Id,
			&row.DiaryDetails.UserId,
			&row.DiaryDetails.Name,
			&row.DiaryDetails.Priv,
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
