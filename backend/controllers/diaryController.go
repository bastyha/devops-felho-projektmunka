package controllers

import (
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/services/diary_service"
	"gardener_social_media/services/post_service"
	"net/http"
)

func RegisterDiaryFunctions() {
	http.Handle("/diaries/{id}/posts/add", decorate(createDiaryPost, []middleware{authMiddleware, uuidExtractor, diaryAccessMiddleware}))
	http.Handle("/diaries/{id}/posts", decorate(getDiaryPosts, []middleware{authMiddleware, uuidExtractor, diaryAccessMiddleware}))
	http.Handle("/diaries/{id}/delete", decorate(deleteDiary, []middleware{authMiddleware, uuidExtractor, diaryAccessMiddleware}))
	http.Handle("/diaries/{id}/change", decorate(changeDiary, []middleware{authMiddleware, uuidExtractor, diaryAccessMiddleware}))
	http.Handle("/diaries/{id}", decorate(getDiary, []middleware{authMiddleware, uuidExtractor, diaryAccessMiddleware}))
	http.Handle("/diaries/search", decorate(searchDiaries, []middleware{authMiddleware}))
	http.Handle("/diaries", decorate(createDiary, []middleware{authMiddleware}))
}

func getDiary(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	diaryWithUser, err := diary_service.GetDiary(&extra.pathId, extra.u)
	if err != nil {
		return nil, err
	}

	return diaryWithUser, nil
}

func getDiaryPosts(w http.ResponseWriter, r *http.Request, extra extraArgs) (any, error) {
	return post_service.GetDiaryPosts(&extra.pathId)
}

func createDiary(w http.ResponseWriter, r *http.Request, extra extraArgs) (any, error) {
	r.ParseMultipartForm(10 << 20)

	diary := models.Diary{
		UserId: extra.u.Id,
	}

	diaryName := r.FormValue("Name")
	if diaryName == "" {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	diary.Name = diaryName

	priv := r.FormValue("Priv")
	switch priv {
	case "true":
		diary.Priv = true
	case "false":
		diary.Priv = false
	default:
		return nil, errs.NewErr(http.StatusBadRequest)
	}


	newId, err := diary_service.CreateDiary(diary)
	if err != nil {
		return nil, err
	}

	post, err := parseIntoPost(r)
	if err != nil {
		return newId, nil
	}
	post.UserId = extra.u.Id
	post.DiaryId = newId
	err = post_service.CreatePost(post)

	return newId, nil
}

func createDiaryPost(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {

	post, err := parseIntoPost(r)
	if err != nil {
		return nil, err
	}
	post.DiaryId = &extra.pathId
	post.UserId = extra.u.Id

	err = post_service.CreatePost(post)
	if err != nil {
		return nil, errs.NewErr(
			http.StatusInternalServerError,
			"Failed to create post for diary. Caused by:",
			err.Error(),
		)
	}
	BroadcastById(extra.pathId, "POSTS")
	return http.StatusCreated, nil
}

func deleteDiary(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	err :=  diary_service.DeleteDiary(&extra.pathId, extra.u.Id)
	if err != nil {
		return nil, err
	}
	return http.StatusOK, nil
}

func changeDiary(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	req := models.Diary{
		Id: &extra.pathId,
		UserId: extra.u.Id,
	}

	r.ParseMultipartForm(10 << 20)
	name := r.FormValue("Name")
	if name ==  "" {
		return nil, errs.BadRequestErr{}
	}
	req.Name = name

	priv := r.FormValue("Priv")
	switch priv {
	case "true":
		req.Priv = true
	case "false":
		req.Priv = false
	default:
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	d, err := diary_service.Update(req)
	if err != nil {
		return nil, err
	}
	BroadcastById(extra.pathId, "DIARY")
	return d, nil
}

func searchDiaries(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	queryParams := r.URL.Query()
	searchTerm := queryParams.Get("q")

	diaries, err := diary_service.Search(searchTerm)
	if err != nil {
		return nil, err
	}
	return  diary_service.FilterDiaryWithUser(diaries, extra.u), nil
}

func diaryAccessMiddleware(fn customHandler) customHandler {
	return func(
		w http.ResponseWriter,
		r *http.Request,
		extra extraArgs,
	) (any, error) {
		if !diary_service.CanUserAccess(&extra.pathId, extra.u) {
			return nil, errs.NewErr(
				http.StatusNotFound,
			)
		}

		return fn(w, r, extra)
	}
}


