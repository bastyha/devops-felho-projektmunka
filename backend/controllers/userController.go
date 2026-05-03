package controllers

import (
	"gardener_social_media/errs"
	"gardener_social_media/services/auth_service"
	"gardener_social_media/services/challenge_service"
	"gardener_social_media/services/diary_service"
	"gardener_social_media/services/forum_service"
	"gardener_social_media/services/user_service"
	"net/http"
)

func RegisterUserFunctions() {
	http.Handle("/users/{id}/forums/owned", decorate(getOwnedForums, []middleware{authMiddleware, uuidExtractor, limitExtractor}))
	http.Handle("/users/{id}/forums/contributed", decorate(getContributedForums, []middleware{authMiddleware, uuidExtractor, limitExtractor}))
	http.Handle("/users/{id}/diaries", decorate(getDiaries, []middleware{authMiddleware, uuidExtractor, limitExtractor}))
	http.Handle("/users/{id}/challenges", decorate(getChallenges, []middleware{authMiddleware, uuidExtractor, limitExtractor}))
	http.Handle("/users/{id}", decorate(getUser, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/users/change", decorate(changeUser, []middleware{authMiddleware}))
}

func getUser(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {

	user, err := user_service.GetUserById(&extra.pathId)
	if err != nil {
		return nil, errs.NewErr(http.StatusNotFound)
	}

	return user, nil
}

func getDiaries(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {

	diaries, err := diary_service.GetDiaries(&extra.pathId, extra.limit )
	if err != nil {
		return nil, errs.NewErr(
			http.StatusInternalServerError,
			"Error while fetching diaries:",
			err.Error(),
		)
	}
	filteredDiaries := diary_service.FilterPrivate(diaries, extra.u)

	return filteredDiaries, nil
}

func getOwnedForums(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {
	return forum_service.GetOwnedForums(&extra.pathId, extra.limit)
}

func getContributedForums(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {

	return forum_service.GetContributedForums(&extra.pathId, extra.limit)
}

func changeUser(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {
	r.ParseMultipartForm(10 << 20)
	req, err := verifyUserForm(r)
	if err != nil {
		return nil, err
	}
	// check if passwords are equal
	currentPassword := r.FormValue("CurrentPassword")
	_, err = auth_service.CheckLogin(extra.u.Email, currentPassword)
	if err != nil {
		return nil, errs.ForbiddenErr{}
	}

	if r.FormValue("KeepImage")=="true" && len(req.Image) == 0{
		user, err := user_service.GetUserById(extra.u.Id)
		if err != nil {
			return nil, err
		}
		req.Image = user.Image
	}

	// check if user changed his email too
	if req.Email != extra.u.Email{
		_, err = user_service.GetUserByEmail(req.Email)
		if err == nil {
			return nil, errs.NewErr(http.StatusBadRequest)
		}
	}
	req.Id = extra.u.Id
	req.Password = r.FormValue("Password")
	if req.Password == ""{
		user, err := user_service.GetUserById(extra.u.Id)
		if err != nil {
			return nil, err
		}
		req.Password = user.Password
		token, err := auth_service.ChangeWithToken(req, true)
		return token, err
	}


	if len(req.Password)<8{
		return nil, errs.BadRequestErr{}
	}

	token, err := auth_service.ChangeWithToken(req, false)
	return token, err
}

func getChallenges(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {
	return challenge_service.GetByUser(&extra.pathId, extra.limit)	
}


