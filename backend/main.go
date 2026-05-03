package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/joho/godotenv/autoload"
	_ "github.com/lib/pq"

	"gardener_social_media/controllers"
	"gardener_social_media/models/challenges"
	"gardener_social_media/models/diaries"
	"gardener_social_media/models/forums"
	"gardener_social_media/models/posts"
	"gardener_social_media/models/users"
)


func index(w http.ResponseWriter, r *http.Request){
	fmt.Println("Cathem all: ", r.Method, r.URL)
	http.NotFound(w, r)
}

func checkhealth(w http.ResponseWriter, r *http.Request){
	w.WriteHeader(http.StatusOK)
}

func main(){
	db, err := sqlx.Connect(
		"postgres",
		fmt.Sprintf(
			"host=%s port=%s user=%s dbname=%s sslmode=disable password=%s",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PASSWORD"),
		))

	if err != nil {
		log.Fatalln("Couldn't connect to db: ", err)
	}

	posts.SetDb(db)
	users.SetDb(db)
	diaries.SetDb(db)
	forums.SetDb(db)
	challenges.SetDb(db)

	controllers.RegisterAuthFunctions()
	controllers.RegisterUserFunctions()
	controllers.RegisterDiaryFunctions()
	controllers.RegisterForumFunctions()
	controllers.RegisterPostFunctions()
	controllers.RegisterChallengeFunctions()
	controllers.RegisterWs()

	http.HandleFunc("/checkhealth", checkhealth)
	http.HandleFunc("/", index)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

