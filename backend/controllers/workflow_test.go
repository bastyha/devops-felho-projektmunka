package controllers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"gardener_social_media/models/diaries"
	"gardener_social_media/models/posts"
	"gardener_social_media/models/users"
)

func TestRegistrationLoginAndDiaryCreation(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL and load init.sql to run this API workflow test")
	}

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	defer db.Close()

	users.SetDb(db)
	diaries.SetDb(db)
	posts.SetDb(db)

	RegisterAuthFunctions()
	RegisterDiaryFunctions()

	email := "workflow-" + uuid.Must(uuid.NewV4()).String() + "@example.test"
	var userID, diaryID string
	t.Cleanup(func() {
		if diaryID != "" {
			_, _ = db.Exec("DELETE FROM posts WHERE DiaryId = $1", diaryID)
			_, _ = db.Exec("DELETE FROM diaries WHERE Id = $1", diaryID)
		}
		if userID != "" {
			_, _ = db.Exec("DELETE FROM users WHERE Id = $1", userID)
		}
	})

	registration := multipartRequest(t, http.MethodPost, "/auth/register", map[string]string{
		"Name":     "Workflow Gardener",
		"Email":    email,
		"Password": "garden-workflow-passphrase",
	})
	registerResponse := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(registerResponse, registration)
	if registerResponse.Code != http.StatusOK {
		t.Fatalf("registration status = %d, want %d: %s", registerResponse.Code, http.StatusOK, registerResponse.Body)
	}

	var registrationToken string
	if err := json.Unmarshal(registerResponse.Body.Bytes(), &registrationToken); err != nil {
		t.Fatalf("decode registration token: %v", err)
	}
	registeredUser, err := users.ReadOneByEmail(email)
	if err != nil {
		t.Fatalf("read registered user: %v", err)
	}
	userID = registeredUser.Id.String()

	badLogin := httptest.NewRequest(
		http.MethodPost,
		"/auth/login",
		strings.NewReader(`{"email":"`+email+`","password":"incorrect-password"}`),
	)
	badLoginResponse := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(badLoginResponse, badLogin)
	if badLoginResponse.Code != http.StatusUnauthorized {
		t.Fatalf("invalid-password status = %d, want %d", badLoginResponse.Code, http.StatusUnauthorized)
	}

	login := httptest.NewRequest(
		http.MethodPost,
		"/auth/login",
		strings.NewReader(`{"email":"`+email+`","password":"garden-workflow-passphrase"}`),
	)
	loginResponse := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(loginResponse, login)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d: %s", loginResponse.Code, http.StatusOK, loginResponse.Body)
	}

	var token string
	if err := json.Unmarshal(loginResponse.Body.Bytes(), &token); err != nil {
		t.Fatalf("decode login token: %v", err)
	}
	createDiary := multipartRequest(t, http.MethodPost, "/diaries", map[string]string{
		"Name":        "Spring seedlings",
		"Priv":        "false",
		"TextContent": "Sowed the first tomatoes.",
	})
	createDiary.Header.Set("Authorization", "Bearer "+token)
	createDiaryResponse := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(createDiaryResponse, createDiary)
	if createDiaryResponse.Code != http.StatusOK {
		t.Fatalf("diary creation status = %d, want %d: %s", createDiaryResponse.Code, http.StatusOK, createDiaryResponse.Body)
	}
	if err := json.Unmarshal(createDiaryResponse.Body.Bytes(), &diaryID); err != nil {
		t.Fatalf("decode diary id: %v", err)
	}

	var persistedPosts int
	if err := db.Get(&persistedPosts, "SELECT count(*) FROM posts WHERE DiaryId = $1", diaryID); err != nil {
		t.Fatalf("verify diary post persistence: %v", err)
	}
	if persistedPosts != 1 {
		t.Fatalf("persisted diary posts = %d, want 1", persistedPosts)
	}
}

func multipartRequest(t *testing.T, method, path string, fields map[string]string) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatalf("write multipart field %q: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart request: %v", err)
	}
	request := httptest.NewRequest(method, path, body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}
