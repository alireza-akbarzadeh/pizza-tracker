package main

import (
	"log"
	"slices"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/techies/pizza-tracker/internal/models"
)

// RegisterCustomValidator registers custom validators
func RegisterCustomValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		err := v.RegisterValidation("valid_pizza_type", createSliceValidator(models.PizzaTypes))
		if err != nil {
			log.Println(err)
		}
		err = v.RegisterValidation("valid_pizza_size", createSliceValidator(models.PizzaSizes))
		if err != nil {
			log.Println(err)
		}
	}

}

// createSliceValidator creates a validator for a slice of strings
func createSliceValidator(allowedValues []string) validator.Func {
	return func(fl validator.FieldLevel) bool {
		return slices.Contains(allowedValues, fl.Field().String())
	}
}
