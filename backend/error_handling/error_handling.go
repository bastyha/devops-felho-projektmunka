package error_handling

import "net/http"

type ErrorHandledRouter func(w http.ResponseWriter, r *http.Request) *GenericError

type ErrorHandledPath struct{
	Path string
	Fn ErrorHandledRouter
}

type GenericError struct{
	Msg string
	Code int
}

func (e GenericError) Error() string{
	return e.Msg
}


func (fn ErrorHandledRouter) ServeHTTP(w http.ResponseWriter, r *http.Request){
	if err:= fn(w, r); err != nil{
		w.WriteHeader(err.Code)
	}
}
