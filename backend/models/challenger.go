package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

type ChallengerOwn struct {
	Score         *int
	ChallengeDate time.Time
}

type Challenger struct {
	Challenge Challenge
	Diary     Diary
	ChallengerOwn
}

type ChallengerData struct {
	Diary Diary
	User  UserDTO
	ChallengerOwn
}

type ChallengerChanger struct {
	DiaryId *uuid.UUID
	Score*   int
}
