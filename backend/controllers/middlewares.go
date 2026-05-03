package controllers

import (
	"fmt"
	"gardener_social_media/errs"
	"gardener_social_media/services/auth_service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofrs/uuid/v5"
)

func uuidExtractor(fn customHandler) customHandler {
	return func(w http.ResponseWriter, r *http.Request, extra extraArgs) (any, error) {
		id := r.PathValue("id")
		if id == "" {
			return nil, errs.NewErr(http.StatusBadRequest)
		}
		pathId, err := uuid.FromString(id)
		if err != nil {
			return nil, errs.NewErr(http.StatusBadRequest)
		}
		extra.pathId = pathId
		return fn(w, r, extra)
	}
}

func authMiddleware(fn customHandler) customHandler {
	return func(
		w http.ResponseWriter,
		r *http.Request,
		extra extraArgs) (any, error) {
		// handle auth
		authorization := r.Header.Get("Authorization")
		if authorization == "" {
			fmt.Println("No auth")
			return nil, errs.NewErr(http.StatusUnauthorized)
		}

		token := strings.Replace(authorization, "Bearer ", "", 1)
		parsedUser, err := auth_service.CheckToken(token)
		if err != nil {
			fmt.Println("Bad token")
			return nil, errs.NewErr(http.StatusUnauthorized)
		}
		extra.u = parsedUser
		return fn(w, r, extra)
	}
}

func adminMiddleware(fn customHandler) customHandler {
	return func(
		w http.ResponseWriter,
		r *http.Request,
		extra extraArgs) (any, error) {
		// handle auth

		if !extra.u.Admin{
			return nil, errs.NewErr(http.StatusForbidden)
		}
		return fn(w, r, extra)
	}
}

func limitExtractor(fn customHandler) customHandler {
	return func(w http.ResponseWriter, r *http.Request, extra extraArgs) (any, error) {
		queryParams := r.URL.Query()
		sLimit := queryParams.Get("limit")
		limit, err := strconv.Atoi(sLimit)

		if sLimit != "" && err != nil {
			return nil, errs.NewErr(http.StatusBadRequest)
		}

		if sLimit == "" {
			limit = 10
		}
		extra.limit = limit
		return fn(w, r, extra)
	}
}
