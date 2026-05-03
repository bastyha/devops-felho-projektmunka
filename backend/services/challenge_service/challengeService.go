package challenge_service

import (
	"gardener_social_media/models"
	"gardener_social_media/models/challenges"
	"gardener_social_media/services/user_service"
	"regexp"
	"time"

	"github.com/gofrs/uuid/v5"
)

func GetByUser(userId *uuid.UUID, limit int) ([]models.Challenger, error) {
	res, err := challenges.ReadContributed(userId)
	if err != nil {
		return nil, err
	}
	if limit > 0 && limit < len(res) {
		return res[:limit], nil
	}
	return res, nil
}

func Search(searchTerm string) ([]models.Challenge, error) {
	expr, err := regexp.Compile(`(?:email:(?P<email>\S*)\s?)?(?P<query>.*)?`)
	if err != nil {
		return nil, err
	}
	matches := expr.FindStringSubmatch(searchTerm)
	email:= matches[1]
	query := matches[2]
	if matches == nil || (email == "" && query == "") {
		return challenges.Search()
	}
	if email == "" {
		return challenges.SearchByTitle(query)
	}
	user, err := user_service.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if query == "" {
		return challenges.SearchByUserId(user.Id)
	}
	return challenges.SearchByUserIdAndTitle(user.Id, matches[2])
}

func Get(id *uuid.UUID) (models.Challenge, error) {
	return challenges.ReadOne(id)
}

func GetChallengers(id *uuid.UUID) ([]models.ChallengerData, error) {
	return challenges.ReadChallengers(id)
}

func Create(partial models.Challenge) (models.Challenge, error) {
	return challenges.Create(partial)
}

func Update(old models.Challenge) (models.Challenge, error) {
	return challenges.Update(old)
}

func UpdateScores(id *uuid.UUID, scores []models.ChallengerChanger) error {
	var err error = nil
	for _, v := range scores {
		err = challenges.UpdateScore(*id, v.DiaryId, v.Score)
	}
	return err
}

func GetCompatible(id *uuid.UUID, userId *uuid.UUID) ([]models.Diary, error) {
	return challenges.GetCompatible(id, userId)
}

func SubmitDiary(challId *uuid.UUID, diaryId *uuid.UUID) error {
	return challenges.SubmitDiary(challId, diaryId, time.Now().UTC())
}

func ClearSubmission(challId *uuid.UUID, diaryId *uuid.UUID) error {
	return challenges.ClearSubmission(challId, diaryId )
}

func Delete(id *uuid.UUID)error{
	return challenges.Delete(id)
}

