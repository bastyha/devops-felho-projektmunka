package models

import "github.com/gofrs/uuid/v5"

type Diary struct{
	Id *uuid.UUID 
  UserId *uuid.UUID 
  Name string 
  Priv bool 
}

type DiaryWithUser struct{
	DiaryDetails Diary
	User UserDTO
}
