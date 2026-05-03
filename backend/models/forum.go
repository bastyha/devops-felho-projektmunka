package models

import (
	"github.com/gofrs/uuid/v5"
)

type Forum struct{
  Id *uuid.UUID
  Name string
  Owner *uuid.UUID
  Category string
}

type ForumDTO struct{
	ForumDetails Forum
	Owner UserDTO
}

type ForumPosts struct{
	Posts []Post
	Solution *Post
}
