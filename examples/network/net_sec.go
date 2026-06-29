package main

import (
	"net/http"

	"github.com/go-playground/validator/v10"
)

func validate(r *http.Request) error {
	var user struct {
		Name  string `validate:"required"`
		Email string `validate:"email"`
	}
	err := validator.New().Struct(user)
	if err != nil {
		return err
	}
	return nil
}
