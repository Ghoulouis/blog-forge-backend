package model

import "errors"

var ErrForbidden = errors.New("forbidden")

type ErrorResponse struct {
	Error string `json:"error" example:"internal server error"`
}
