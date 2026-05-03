package diary_service

import (
	"gardener_social_media/models"
	"gardener_social_media/models/diaries"
	"gardener_social_media/models/users"
	"regexp"
	"strings"

	"github.com/gofrs/uuid/v5"
)

func GetDiaries(userId *uuid.UUID, limit int) ([]models.Diary, error) {
	diaries, err := diaries.ReadAllForUser(userId)
	if err != nil {
		return nil, err
	}
	if limit > 0 && limit < len(diaries) {
		return diaries[:limit], nil
	}
	return diaries, nil
}

func FilterPrivate(unfiltered []models.Diary, requestingUser models.UserDTO) []models.Diary {
	filtered := []models.Diary{}
	for _, diary := range unfiltered {
		if !diary.Priv || *diary.UserId == *requestingUser.Id {
			filtered = append(filtered, diary)
		}
	}
	return filtered
}

func FilterDiaryWithUser(unfiltered []models.DiaryWithUser, requestingUser models.UserDTO) []models.DiaryWithUser {
	filtered := []models.DiaryWithUser{}
	for _, diary := range unfiltered {
		if !diary.DiaryDetails.Priv || *diary.User.Id == *requestingUser.Id {
			filtered = append(filtered, diary)
		}
	}
	return filtered
}

func CanUserAccess(id *uuid.UUID, requestingUser models.UserDTO) bool {
	diary, err := diaries.ReadOne(id)
	if err != nil {
		return false
	}
	if diary.Priv && *diary.UserId != *requestingUser.Id {
		return false
	}
	return true
}

func GetDiary(id *uuid.UUID, requestingUser models.UserDTO) (models.DiaryWithUser, error) {
	diary, err := diaries.ReadOne(id)
	if err != nil {
		return models.DiaryWithUser{}, err
	}

	owner, err := users.ReadOne(diary.UserId)
	if err != nil {
		return models.DiaryWithUser{}, err
	}

	return models.DiaryWithUser{
		DiaryDetails: diary,
		User:         owner.ToDto(),
	}, nil
}

func CreateDiary(diary models.Diary) (*uuid.UUID, error) {
	id, err := diaries.Create(diary)
	return id, err
}

func DeleteDiary(id *uuid.UUID, userId *uuid.UUID) error {
	return diaries.Delete(id, userId)
}

func Update(diary models.Diary) (models.Diary, error) {
	return diaries.Update(diary)
}

func Search(searchTerm string) ([]models.DiaryWithUser, error) {
	expr, err := regexp.Compile(`(?:email:(?P<email>\S*)\s?)?(?P<query>.*)?`)
	if err != nil {
		return []models.DiaryWithUser{}, err
	}
	matches := expr.FindStringSubmatch(searchTerm)

	res, err := diaries.ReadAllWithUser()
	if err != nil {
		return nil, err
	}
	if matches == nil {
		return res, nil
	}
	email := matches[1]
	query := matches[2]

	if email != "" {
		res = filter(
			res,
			func(dwu models.DiaryWithUser) bool {
				return dwu.User.Email == email
			},
		)
	}
	if query != "" {
		res = filter(
			res,
			func(dwu models.DiaryWithUser) bool {
				return strings.Contains(
					strings.ToLower(dwu.DiaryDetails.Name),
					strings.ToLower(query))
			},
		)
	}
	return res, nil
}

func filter(data []models.DiaryWithUser, fn func(models.DiaryWithUser) bool) []models.DiaryWithUser {
	res := []models.DiaryWithUser{}
	for _, v := range data {
		if fn(v) {
			res = append(res, v)
		}
	}
	return res
}
