package post_service

import (
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/models/diaries"
	"gardener_social_media/models/forums"
	"gardener_social_media/models/posts"
	"regexp"
	"strings"

	"github.com/gofrs/uuid/v5"
)

func GetPost(id* uuid.UUID)(models.Post, error	){
	return posts.ReadOne(id)
}

func GetForumPosts(id *uuid.UUID) (models.ForumPosts, error) {
	formPosts, err := posts.ReadAllWithForumId(id)
	if err != nil {
		return models.ForumPosts{}, err
	}

	res := models.ForumPosts{
		Posts:    formPosts,
		Solution: nil,
	}

	solution, err := posts.ReadSolutionForForum(id)
	if err != nil {
		return res, nil
	}
	res.Solution = &solution
	return res, nil
}

func CreatePost(p models.Post) error {
	return posts.Create(p)
}

func GetDiaryPosts(id *uuid.UUID) ([]models.Post, error) {
	return posts.ReadAllWithDiaryId(id)
}

func DeletePost(id *uuid.UUID) (models.Post, error) {
	return posts.Delete(id)
}

func Update(post models.Post) error{
	return posts.Update(post)
}

func SolveForum(foumId *uuid.UUID, postId *uuid.UUID, userId *uuid.UUID) error {
	forum, err := forums.ReadOne(foumId)
	if err != nil {
		return err
	}
	if *forum.Owner != *userId {
		return errs.ForbiddenErr{Msg: "Not the owner"}
	}
	newSolution, err := posts.ReadOne(postId)
	if err != nil || *newSolution.ForumId != *foumId {
		return errs.BadRequestErr{Msg: "New solution does not exist"}
	}

	if newSolution.Solution{
		newSolution.Solution = false
		err := posts.Update(newSolution)
		return err
	}

	solution, err := posts.ReadSolutionForForum(foumId)
	if err == nil {
		solution.Solution = false
		err := posts.Update(solution)
		if err != nil {
			return err
		}
	}

	newSolution.Solution = true
	err = posts.Update(newSolution)
	return err
}

func Search(searchTerm string) ([]models.PostDTO, error) {
	expr, err := regexp.Compile(`(?:email:(?P<email>\S*)\s?)?(?P<query>.*)?`)
	if err != nil {
		return nil, err
	}
	matches := expr.FindStringSubmatch(searchTerm)
	res, err := posts.ReadAll()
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
			func(p models.PostDTO) bool {
				return p.User.Email == email
			},
		)
	}

	if query != "" {
		res = filter(
			res,
			func(p models.PostDTO) bool {
				return strings.Contains(
					strings.ToLower(p.Post.TextContent),
					strings.ToLower(query))
			},
		)
	}
	return res, nil
}

func FilterPrivate(unfiltered []models.PostDTO, requesingUser models.UserDTO) ([]models.PostDTO, error) {

	allDiaries, err := diaries.ReadAll()
	if err != nil {
		return nil, err
	}
	type visibility struct {
		Priv   bool
		UserId uuid.UUID
	}

	mappedDiaries := make(map[uuid.UUID]visibility)

	for _, diary := range allDiaries {
		mappedDiaries[*diary.Id] = visibility{
			diary.Priv,
			*diary.UserId,
		}
	}

	filtered := []models.PostDTO{}
	for _, postDTO := range unfiltered {
		if postDTO.Post.DiaryId == nil{
			filtered = append(filtered, postDTO)
			continue
		}
		diary := mappedDiaries[*postDTO.Post.DiaryId]
		if !diary.Priv || diary.UserId == *requesingUser.Id {
			filtered = append(filtered, postDTO)
		}
	}
	return filtered, nil
}


func filter(data []models.PostDTO, fn func(models.PostDTO) bool) []models.PostDTO {
	res := []models.PostDTO{}
	for _, v := range data {
		if fn(v) {
			res = append(res, v)
		}
	}
	return res
}

