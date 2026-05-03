package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"gardener_social_media/errs"
	"net/http"

	"github.com/gofrs/uuid/v5"
)

func respondJson(data any, w http.ResponseWriter) {
	resString, err := json.Marshal(data)
	if err != nil {
		fmt.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(resString)
}

func extractUuidByName(r *http.Request, name string) (uuid.UUID, error) {
	id := r.PathValue(name)
	if id == "" {
		return uuid.UUID{}, errors.New("No id given")
	}
	return uuid.FromString(id)
}

func checkErr(err error, w http.ResponseWriter) bool {
	if err == nil {
		return false
	}

	if errors.As(err, &errs.PrivateDiaryError{}) {
		w.WriteHeader(http.StatusForbidden)
		return true
	}
	if errors.As(err, &errs.NotFound{}) {
		w.WriteHeader(http.StatusNotFound)
		return true
	}
	w.WriteHeader(http.StatusInternalServerError)
	return true
}

