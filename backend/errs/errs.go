package errs

import (
	"fmt"
	"strings"

	"github.com/gofrs/uuid/v5"
)

type OwnError interface{
	Error() string;
	Code() int;
}

type genericError struct{
	Msg string
	Status int
}

func (err genericError) Error() string{
	return err.Msg
}

func (err genericError) Code() int{
	return err.Status
}

func NewErr(status int, msg... string) OwnError {
	err := genericError{
		Status: status,
		Msg: "",
	}

	if len(msg)>0{
			err.Msg = strings.Join(msg, " ")
	}
	return err
}

type PrivateDiaryError struct {
	DiaryId *uuid.UUID
	RequestingUser *uuid.UUID
}

func (p PrivateDiaryError) Error() string{
	return fmt.Sprint(
		"Private repository ",
		p.DiaryId.String(),
		" requested by non-owner ",
		p.RequestingUser,
	)
}

type NotFound struct{
	Id *uuid.UUID
}

func (n NotFound) Error() string{
	return fmt.Sprint(
		"Diary '",
		n.Id,
		"' not found",
	)
}

type NoParam struct{}

func (n NoParam) Error() string{
	return "No expected param given"
}
