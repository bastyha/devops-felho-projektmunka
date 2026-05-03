package controllers

import (
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/services/post_service"
	"io"
	"net/http"
	"time"
)

func RegisterPostFunctions() {
	http.Handle("/posts/{id}/change", decorate(changePost, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/posts/{id}", decorate(deletePost, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/posts/search", decorate(searchPosts, []middleware{authMiddleware}))
}

func parseIntoPost(r *http.Request) (models.Post, error) {
	res := models.Post{
		PostDate: time.Now().UTC(),
	}

	r.ParseMultipartForm(10 << 20)

	textContent := r.FormValue("TextContent")
	file, _, err := r.FormFile("ImageContent")
	if textContent == "" && err != nil {
		return models.Post{}, errs.NewErr(http.StatusBadRequest)
	}

	res.TextContent = textContent

	if err == nil {
		imageContent, err := io.ReadAll(file)
		if err != nil {
			return models.Post{}, errs.NewErr(http.StatusBadRequest)
		}
		file.Close()

		fileType := http.DetectContentType(imageContent)
		if fileType != "image/jpeg" && fileType != "image/png" {
			return models.Post{}, errs.NewErr(http.StatusBadRequest)
		}
		res.ImageContent = imageContent
	}

	return res, nil
}

func deletePost(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	post, err:= post_service.DeletePost(&extra.pathId)
	if err != nil {
		return nil, err
	}
	if post.DiaryId != nil{
		BroadcastById(*post.DiaryId, "POSTS" )
	}else{
		BroadcastById(*post.ForumId, "POSTS")
	}
	return http.StatusOK, nil
}

func searchPosts(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	queryParams := r.URL.Query()
	searchTerm := queryParams.Get("q")

	posts, err := post_service.Search(searchTerm)
	if err != nil {
		return nil, err
	}

	return post_service.FilterPrivate(posts, extra.u)
}

func changePost(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	r.ParseMultipartForm(10 << 20)
	r.ParseMultipartForm(10 << 20)

	oldPost, err := post_service.GetPost(&extra.pathId)
	if err != nil {
		return nil, errs.BadRequestErr{}
	}

	post := models.Post{
		PostDate: time.Now().UTC(),
		Solution: oldPost.Solution,
		Id: oldPost.Id,
	}

	textContent := r.FormValue("TextContent")
	file, _, err := r.FormFile("ImageContent")
	if textContent == "" && err != nil {
		if r.FormValue("KeepImage") == "false"{
			return nil, errs.BadRequestErr{}
		}
		if r.FormValue("KeepImage") == "true" && len(oldPost.ImageContent) <= 0{
			return models.Post{}, errs.BadRequestErr{}
		}
	}
	post.TextContent = textContent

	if err == nil {
		imageContent, err := io.ReadAll(file)
		if err != nil {
			return models.Post{}, errs.BadRequestErr{}
		}
		file.Close()

		fileType := http.DetectContentType(imageContent)
		if fileType != "image/jpeg" && fileType != "image/png" {
			return models.Post{}, errs.NewErr(http.StatusBadRequest)
		}
		post.ImageContent = imageContent
	}

	if r.FormValue("KeepImage") == "true" && len(post.ImageContent) == 0 {
		post.ImageContent = oldPost.ImageContent
	}

	err = post_service.Update(post)
	if err != nil {
		return nil, err
	}
	if oldPost.DiaryId != nil{
		BroadcastById(*oldPost.DiaryId, "POSTS")
	}else{
		BroadcastById(*oldPost.ForumId, "POSTS")
	}
	return http.StatusOK, nil
}
