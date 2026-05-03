package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

type Post struct {
	Id           *uuid.UUID
	UserId       *uuid.UUID
	TextContent  string
	ImageContent []byte
	PostDate     time.Time
	Solution     bool
	ForumId      *uuid.UUID
	DiaryId      *uuid.UUID
}

type PostDTO struct {
	Post Post
	User User
}
