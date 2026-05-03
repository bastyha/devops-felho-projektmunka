package errs

import "net/http"

type BadRequestErr struct{
	Msg string
}
func (err BadRequestErr) Error() string{
	return err.Msg
}
func (err BadRequestErr) Code() int{
	return http.StatusBadRequest
}

type ForbiddenErr struct{
	Msg string
}
func (err ForbiddenErr) Error() string{
	return err.Msg
}
func (err ForbiddenErr) Code() int{
	return http.StatusForbidden
}
