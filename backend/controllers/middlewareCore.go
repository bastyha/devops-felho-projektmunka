package controllers

import (
	"fmt"
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"net/http"
	"slices"

	"github.com/gofrs/uuid/v5"
)

type extraArgs struct{
	u models.UserDTO
	pathId uuid.UUID
	limit int
}

type customHandler func(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs) (any, error)

func (fn customHandler) ServeHTTP(w http.ResponseWriter, r *http.Request){
	data, err := fn(w, r, extraArgs{})
	if err != nil {
		if errC, ok := err.(errs.OwnError); ok{
			if errC.Error()!=""{
				fmt.Println(errC.Error())
			}
			w.WriteHeader(errC.Code())
			return
		}
		fmt.Println("Internal server err: ",err)
		w.WriteHeader(http.StatusInternalServerError)
		return 
	}
	if status, ok := data.(int) ; ok{
		w.WriteHeader(status)
		return
	}
	respondJson(data, w)
}

type middleware func(customHandler) customHandler

func decorate(fn customHandler, decorators []middleware) customHandler{
	decorated := fn
	slices.Reverse(decorators)
	for _, decorator  := range decorators {
		decorated = decorator(decorated)
	}
	return decorated
}
