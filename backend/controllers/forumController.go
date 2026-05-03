package controllers

import (
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/services/forum_service"
	"gardener_social_media/services/post_service"
	"gardener_social_media/services/user_service"
	"net/http"
	"slices"
)

func RegisterForumFunctions() {
	http.Handle("/forums/{forumId}/posts/{postId}", decorate(solveForum, []middleware{authMiddleware}))
	http.Handle("/forums/{id}/posts/add", decorate(createForumPost, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/forums/{id}/posts", decorate(getForumPosts, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/forums/{id}/change", decorate(changeForum, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/forums/{id}/users", decorate(getForumUsers, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/forums/{id}/delete", decorate(deleteForum, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/forums/{id}", decorate(getForum, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/forums/search", decorate(searchForums, []middleware{authMiddleware}))
	http.Handle("/forums", decorate(createForum, []middleware{authMiddleware}))
}

func getForumPosts(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {

	forumPosts, err := post_service.GetForumPosts(&extra.pathId)
	if err != nil {
		return nil, errs.NewErr(http.StatusInternalServerError)
	}
	return forumPosts, nil
}

func getForumUsers(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	userMap, err := user_service.GetUsersForForum(&extra.pathId)
	if err != nil {
		return nil, errs.NewErr(
			http.StatusInternalServerError,
			"Unable to get users for forum, Caused by:",
			err.Error(),
		)
	}
	return userMap, nil
}

func getForum(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {

	forumDetails, err := forum_service.GetForumDetails(&extra.pathId)
	if err != nil {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	return forumDetails, nil
}

func createForumPost(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {

	post, err := parseIntoPost(r)
	if err != nil {
		return nil, err
	}
	post.ForumId = &extra.pathId
	post.UserId = extra.u.Id

	err = post_service.CreatePost(post)
	if err != nil {
		return nil, errs.NewErr(
			http.StatusInternalServerError,
			"Failed to create post for forum. Caused by:",
			err.Error(),
		)
	}
	BroadcastById(extra.pathId, "POSTS")
	return http.StatusCreated, nil
}

func createForum(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	r.ParseMultipartForm(10 << 20)

	forum := models.Forum{
		Owner: extra.u.Id,
	}
	forum.Name = r.FormValue("Name")
	if forum.Name == "" {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	category := r.FormValue("Category")
	if !slices.Contains([]string{
		"PEST_HANDLE",
		"IDENTIFICATION",
		"PLANNING",
		"CARE",
		"CHALLENGE",
	}, category) {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	forum.Category = category

	newForum, err := forum_service.CreateForum(forum)
	if err != nil {
		return nil, err
	}

	post, err := parseIntoPost(r)
	if err != nil {
		return newForum.Id, nil
	}
	post.UserId = extra.u.Id
	post.ForumId = newForum.Id
	err = post_service.CreatePost(post)

	return newForum.Id, err
}

func solveForum(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	forumId, err := extractUuidByName(r, "forumId")
	if err != nil {
		return nil, err
	}
	postId, err := extractUuidByName(r, "postId")
	if err != nil {
		return nil, err
	}
	err = post_service.SolveForum(&forumId, &postId, extra.u.Id)
	if err != nil {
		return nil, err
	}
	BroadcastById(forumId, "POSTS")
	return http.StatusOK, nil
}

func changeForum(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	req := models.Forum{
		Id:    &extra.pathId,
		Owner: extra.u.Id,
	}

	r.ParseMultipartForm(10 << 20)
	name := r.FormValue("Name")
	if name == "" {
		return nil, errs.BadRequestErr{}
	}
	req.Name = name

	category := r.FormValue("Category")
	if !slices.Contains([]string{
		"PEST_HANDLE",
		"IDENTIFICATION",
		"PLANNING",
		"CARE",
		"CHALLENGE",
	}, category) {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	req.Category = category

	forums, err := forum_service.Update(req)
	if err != nil {
		return nil, err
	}
	BroadcastById(extra.pathId, "FORUM")
	return forums, nil
}

func searchForums(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	queryParams := r.URL.Query()
	searchTerm := queryParams.Get("q")

	return forum_service.Search(searchTerm)
}

func deleteForum(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {

	return http.StatusOK, forum_service.Delete(&extra.pathId, extra.u)
}
