package challenges

import (
	"gardener_social_media/models"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func SetDb(_db *sqlx.DB) {
	db = _db
}

func Create(challenge models.Challenge) (models.Challenge, error) {
	res := models.Challenge{}
	err := db.Get(&res, `
			INSERT INTO challenges 
				(Title,Description,DueDate)
			VALUES ($1, $2, $3)
			RETURNING *;`,
		challenge.Title,
		challenge.Description,
		challenge.DueDate,
	)

	return res, err
}

func Update(challenge models.Challenge) (models.Challenge, error) {
	res := models.Challenge{}
	err := db.Get(&res, `
			UPDATE challenges
			SET 
				Title = $2,
				Description = $3,
				DueDate = $4
			WHERE Id = $1
			RETURNING *;`,
		challenge.Id,
		challenge.Title,
		challenge.Description,
		challenge.DueDate,
	)

	return res, err
}

func UpdateScore(challengeId uuid.UUID, diaryId *uuid.UUID, score *int) error {
	_, err := db.Exec(`
			UPDATE challengers
			SET Score = $1
			WHERE ChallengeId = $2 
			AND DiaryId = $3;
	`, score, challengeId, diaryId)
	return err
}

func ReadOne(id *uuid.UUID) (models.Challenge, error) {
	res := models.Challenge{}
	err := db.Get(&res, `
		SELECT * FROM challenges
		WHERE id = $1;
	`, id)
	return res, err
}

func ReadChallengers(id *uuid.UUID) ([]models.ChallengerData, error) {
	rows, err := db.Queryx(`
		SELECT challengers.Score, challengers.ChallengeDate, diaries.*,
			users.Id, users.Name, users.Admin, users.Image, Users.Email
		FROM
			challengers,
			diaries,
			users
		WHERE (challengers.DiaryId = diaries.Id AND diaries.UserId = users.Id)
		AND challengers.ChallengeId = $1
		ORDER BY Score DESC
		;`, id)
	if err != nil {
		return nil, err
	}

	res := []models.ChallengerData{}
	for rows.Next() {
		row := models.ChallengerData{}
		err := rows.Scan(
			&row.Score,
			&row.ChallengeDate,
			&row.Diary.Id,
			&row.Diary.UserId,
			&row.Diary.Name,
			&row.Diary.Priv,
			&row.User.Id,
			&row.User.Name,
			&row.User.Admin,
			&row.User.Image,
			&row.User.Email,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, row)
	}

	return res, nil
}

func ReadContributed(userId *uuid.UUID) ([]models.Challenger, error) {
	res := []models.Challenger{}
	rows, err := db.Queryx(`
		SELECT 
			challenges.*,
			challengers.Score, challengers.ChallengeDate,
			diaries.*
		From challenges, challengers, diaries
		WHERE (challenges.Id = challengers.ChallengeId AND challengers.DiaryId = diaries.Id)
		AND diaries.UserId = $1
		ORDER BY challengers.ChallengeDate DESC
	`, userId)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		row, err := parse(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, row)
	}
	return res, nil
}

func SearchByTitle(title string) ([]models.Challenge, error) {
	res := []models.Challenge{}
	err := db.Select(&res, `
		SELECT *
		FROM challenges
		WHERE lower(Title) LIKE '%' || lower($1) ||'%' 
		ORDER BY DueDate DESC;
	`, title)
	return res, err
}

func Search() ([]models.Challenge, error) {
	res := []models.Challenge{}
	err := db.Select(&res, `
	 	SELECT *
		FROM challenges 
		ORDER BY DueDate DESC
	`)
	return res, err
}

func SearchByUserId(userId *uuid.UUID) ([]models.Challenge, error) {
	res := []models.Challenge{}
	err := db.Select(&res, `
	 	SELECT DISTINCT 
			id, Title, Description, DueDate
		FROM 
		(
			SELECT challenges.*
			FROM challenges, challengers, diaries
			WHERE (challenges.Id = challengers.ChallengeId AND challengers.DiaryId = diaries.Id)
			AND diaries.userId = $1
			ORDER BY challengers.ChallengeDate DESC
		)
	`, userId)
	return res, err
}

func SearchByUserIdAndTitle(userId *uuid.UUID, title string) ([]models.Challenge, error) {
	res := []models.Challenge{}
	err := db.Select(&res, `
	 	SELECT DISTINCT 
			id, Title, Description, DueDate
		(
			SELECT challenges.*
			FROM challenges, challengers, diaries
			WHERE (challenges.Id = challengers.ChallengeId AND challengers.DiaryId = diaries.Id)
			AND diaries.UserId = $1
			AND lower(challenges.Title) LIKE '%' || lower($2) || '%'
			ORDER BY challengers.ChallengeDate DESC
		)
	`, userId, title)
	return res, err
}

func GetCompatible(id *uuid.UUID, userId *uuid.UUID) ([]models.Diary, error) {
	res := []models.Diary{}
	err := db.Select(&res, `
			SELECT * FROM diaries
			WHERE Priv = false 
			AND diaries.UserId = $2
			AND id NOT IN(
				SELECT diaries.id FROM diaries, challengers
				WHERE challengers.diaryId = diaries.id
				AND challengers.challengeId = $1
			);
	`, id, userId)
	return res, err
}

func SubmitDiary(challId *uuid.UUID, diaryId *uuid.UUID, time time.Time) error {
	_, err := db.Exec(`
		INSERT INTO challengers( ChallengeId, DiaryId, ChallengeDate )
		VALUES ($1, $2, $3);
	`, challId, diaryId, time)
	return err
}

func ClearSubmission(challId *uuid.UUID, diaryId *uuid.UUID) error {
	_, err := db.Exec(`
		DELETE FROM challengers WHERE challengeid = $1 AND diaryid = $2;
	`, challId, diaryId)
	return err
}

func Delete(id *uuid.UUID) error {
	_, err := db.Exec(`
		DELETE FROM challenges WHERE id = $1;
	`, id)
	return err
}

func parse(rows *sqlx.Rows) (models.Challenger, error) {
	row := models.Challenger{}
	err := rows.Scan(
		&row.Challenge.Id,
		&row.Challenge.Title,
		&row.Challenge.Description,
		&row.Challenge.DueDate,
		&row.Score,
		&row.ChallengeDate,
		&row.Diary.Id,
		&row.Diary.UserId,
		&row.Diary.Name,
		&row.Diary.Priv,
	)
	return row, err
}
