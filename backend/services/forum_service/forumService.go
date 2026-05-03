package forum_service

import (
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/models/forums"
	"gardener_social_media/models/users"
	"regexp"
	"strings"

	"github.com/gofrs/uuid/v5"
)

func GetForumDetails(id *uuid.UUID) (models.ForumDTO, error) {
	forum, err := forums.ReadOne(id)
	if err != nil {
		return models.ForumDTO{}, err
	}
	user, err := users.ReadOne(forum.Owner)
	if err != nil {
		return models.ForumDTO{}, err
	}
	return models.ForumDTO{
		ForumDetails: forum,
		Owner:        user.ToDto(),
	}, nil
}

func GetOwnedForums(userId *uuid.UUID, limit int) ([]models.Forum, error) {
	forums, err := forums.ReadAllOwnedByUser(userId)
	if err != nil {
		return nil, err
	}
	if limit > 0 && limit < len(forums) {
		return forums[:limit], nil
	}
	return forums, nil
}

func GetContributedForums(userId *uuid.UUID, limit int) ([]models.Forum, error) {
	forums, err := forums.ReadAllContributedByUser(userId)
	if err != nil {
		return nil, err
	}
	if limit > 0 && limit < len(forums) {
		return forums[:limit], nil
	}
	return forums, nil
}

func CreateForum(forum models.Forum) (models.Forum, error) {
	return forums.Create(forum)
}

func Update(forum models.Forum) (models.Forum, error) {
	return forums.Update(forum)
}

func Search(searchTerm string) ([]models.ForumDTO, error) {
	expr, err := regexp.Compile(`(?:email:(?P<email>\S*)\s?)?(?P<query>.*)?`)
	if err != nil {
		return nil, err
	}
	matches := expr.FindStringSubmatch(searchTerm)

	res, err := forums.ReadAllWithUser()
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
			func(fd models.ForumDTO) bool {
				return fd.Owner.Email == email
			},
		)
	}

	if query != "" {
		res = filter(
			res,
			func(fd models.ForumDTO) bool {
				return strings.Contains(
					strings.ToLower(fd.ForumDetails.Name),
					strings.ToLower(query))
			},
		)
	}
	return res, nil
}

func Delete(id *uuid.UUID, u models.UserDTO)error{
	f, err := forums.ReadOne(id)
	if err != nil {
		return err
	}
	if *f.Owner != *u.Id{
		return errs.ForbiddenErr{}
	}
	return forums.Delete(f.Id)
}


func filter(data []models.ForumDTO, fn func(models.ForumDTO) bool) []models.ForumDTO {
	res := []models.ForumDTO{}
	for _, v := range data {
		if fn(v) {
			res = append(res, v)
		}
	}
	return res
}
