package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

type Challenge struct{
  Id *uuid.UUID
  Title string
  Description string
  DueDate time.Time
}
