package api

import stderrors "errors"

var (
	ErrBadRequest           = stderrors.New("bad request")
	ErrNotFound             = stderrors.New("not found")
	ErrUnexpectedStatusCode = stderrors.New("unexpected status code")
)
