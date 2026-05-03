package controllers

import (
	"encoding/json"
	"gardener_social_media/errs"
	"gardener_social_media/models"
	"gardener_social_media/services/challenge_service"
	"net/http"

	"github.com/gofrs/uuid/v5"
)

func RegisterChallengeFunctions() {
	http.Handle("/challenges/{id}/challengers", decorate(getChallengers, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/challenges/{id}/scores/update", decorate(saveScores, []middleware{authMiddleware, uuidExtractor, adminMiddleware}))
	http.Handle("/challenges/{id}/update", decorate(updateChallenge, []middleware{authMiddleware, uuidExtractor, adminMiddleware}))
	http.Handle("/challenges/{id}/diaries", decorate(getCompatibleDiaries, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/challenges/{id}/submit", decorate(submitDiary, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/challenges/{id}/clear", decorate(clearSubmission, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/challenges/{id}/delete", decorate(deleteChallenge, []middleware{authMiddleware, uuidExtractor, adminMiddleware}))
	http.Handle("/challenges/{id}", decorate(getChallenge, []middleware{authMiddleware, uuidExtractor}))
	http.Handle("/challenges/create", decorate(createChallenge, []middleware{authMiddleware, adminMiddleware}))
	http.Handle("/challenges/search", decorate(searchChallenges, []middleware{authMiddleware}))
}

func searchChallenges(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	queryParams := r.URL.Query()
	searchTerm := queryParams.Get("q")

	return challenge_service.Search(searchTerm)
}

func getChallenge(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	return challenge_service.Get(&extra.pathId)
}

func getChallengers(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	res, err := challenge_service.GetChallengers(&extra.pathId)
	return res, err
}

func saveScores(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	req := []models.ChallengerChanger{}
	err := json.NewDecoder(r.Body).Decode(&req)
	err = challenge_service.UpdateScores(&extra.pathId, req)
	if err != nil {
		return nil, err
	}
	BroadcastById(extra.pathId, "SCORES")
	return http.StatusOK, err
}

func updateChallenge(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	req := models.Challenge{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, errs.BadRequestErr{}
	}
	req.Id = &extra.pathId
	challenge, err := challenge_service.Update(req)
	if err != nil {
		return nil, err
	}
	BroadcastById(extra.pathId, "CHALLENGE")
	return challenge, nil
}

func createChallenge(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	req := models.Challenge{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, errs.BadRequestErr{}
	}
	return challenge_service.Create(req)
}

func getCompatibleDiaries(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	return challenge_service.GetCompatible(&extra.pathId, extra.u.Id)
}


func submitDiary(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	temp := struct{
		DiaryId *uuid.UUID
	}{}
	err := json.NewDecoder(r.Body).Decode(&temp)
	if err != nil {
		return nil, errs.BadRequestErr{}
	}
	err = challenge_service.SubmitDiary(&extra.pathId, temp.DiaryId)
	if err != nil {
		return nil, err
	}
	BroadcastById(extra.pathId, "SCORES")

	return http.StatusOK, nil
}

func clearSubmission(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	temp := struct{
		DiaryId *uuid.UUID
	}{}
	err := json.NewDecoder(r.Body).Decode(&temp)
	if err != nil {
		return nil, errs.BadRequestErr{}
	}
	 err = challenge_service.ClearSubmission(&extra.pathId, temp.DiaryId)
	 if err != nil {
	 	return nil, err
	 }
	 BroadcastById(extra.pathId, "SCORES")
	return http.StatusOK, nil
}

func deleteChallenge(
	w http.ResponseWriter,
	r *http.Request,
	extra extraArgs,
) (any, error) {
	err := challenge_service.Delete(&extra.pathId)
	if err != nil {
		return nil, err
	}
	return http.StatusOK, nil
}

