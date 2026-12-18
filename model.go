package main

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type Member struct {
	ID            string    `json:"id"`
	FullName      string    `json:"fullName"`
	BaptismalName string    `json:"baptismalName,omitempty"`
	DOB           string    `json:"dob"`
	Parish        string    `json:"parish"`
	Phone         string    `json:"phone"`
	Email         string    `json:"email,omitempty"`
	Gender        string    `json:"gender"`
	RegisteredAt  time.Time `json:"registeredAt"`
}

type RegisterRequest struct {
	FullName      string `json:"fullName"`
	BaptismalName string `json:"baptismalName"`
	DOB           string `json:"dob"`
	Parish        string `json:"parish"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Gender        string `json:"gender"`
}

var phoneRegex = regexp.MustCompile(`^(09|07)\d{8}$`)
var emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Validate returns a map of field -> error message, empty if valid.
func (r RegisterRequest) Validate() map[string]string {
	errs := map[string]string{}

	if strings.TrimSpace(r.FullName) == "" {
		errs["fullName"] = "full name is required"
	}
	if strings.TrimSpace(r.Parish) == "" {
		errs["parish"] = "parish is required"
	}
	if _, err := time.Parse("2006-01-02", r.DOB); err != nil {
		errs["dob"] = "valid date of birth (YYYY-MM-DD) is required"
	}
	if !phoneRegex.MatchString(r.Phone) {
		errs["phone"] = "valid phone number required (09xxxxxxxx or 07xxxxxxxx)"
	}
	if r.Email != "" && !emailRegex.MatchString(r.Email) {
		errs["email"] = "invalid email format"
	}
	if r.Gender != "" && r.Gender != "male" && r.Gender != "female" {
		errs["gender"] = "gender must be 'male' or 'female'"
	}

	return errs
}

var ErrNotFound = errors.New("member not found")
