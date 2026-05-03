package controllers

import (
	"encoding/json"
	"fmt"
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/services/auth_service"
	"gardener_social_media/services/user_service"
	"io"
	"net/http"
)

func RegisterAuthFunctions() {
	http.Handle("/auth/login", decorate(login, []middleware{}))
	http.Handle("/auth/register", decorate(register, []middleware{}))
}

func login(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	if req.Email == "" || req.Password == "" {
		return nil, errs.NewErr(http.StatusBadRequest)
	}
	user, err := auth_service.CheckLogin(req.Email, req.Password)
	if err != nil {
		return nil, errs.NewErr(http.StatusUnauthorized)
	}
	signedToken, err := auth_service.GenerateToken(user)
	if err != nil {
		return nil, errs.NewErr(http.StatusInternalServerError)
	}
	return signedToken, nil
}

func register(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error) {
	r.ParseMultipartForm(10 << 20)

	req, err := verifyUserForm(r)
	if err != nil {
		return nil, err
	}
	_, err = user_service.GetUserByEmail(req.Email)
	if err == nil {
		return nil, errs.BadRequestErr{}
	}

	req.Password = r.FormValue("Password")
	if len(req.Password)<8{
		return nil, errs.BadRequestErr{}
	}

	token, err := auth_service.RegisterWithToken(req)
	if err != nil {
		fmt.Println("Error while registering: ", err)
		return nil, errs.NewErr(http.StatusInternalServerError)
	}
	return token, nil
}

func verifyUserForm(
	r *http.Request,
) (models.User, error) {
	r.ParseMultipartForm(10 << 20)

	req := models.User{
		Name:  r.FormValue("Name"),
		Email: r.FormValue("Email"),
	}

	if req.Name == "" || req.Email == ""  {
		return req, errs.BadRequestErr{}
	}

	file, _, err := r.FormFile("Image")
	if err == nil{
		image, err := io.ReadAll(file)
		if err != nil {
			return req, errs.BadRequestErr{}
		}
		file.Close()

		fileType := http.DetectContentType(image)
		if fileType != "image/jpeg" && fileType != "image/png" {
			return req, errs.NewErr(http.StatusBadRequest)
		}
		req.Image = image
	}

	return req, nil
}
