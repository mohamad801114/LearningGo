package main

import (
	"fmt"
	"net/url"
	"regexp"
	"unicode/utf8"
)

type FormErrors struct {
	Message    map[string][]string
	ErrorCodes []int
}

const (
	Required = iota
	MinLength
	MaxLength
	NoMatches
	PasswordMismatch
	EmailDoesNotExist
	UnSupportedError
	ConfirmPasswordDoesnotMatch
	NoError
)

var EmailRx = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func MakeNewError() *FormErrors {
	return &FormErrors{
		Message:    make(map[string][]string),
		ErrorCodes: []int{},
	}
}

func (e FormErrors) Add(fields, message string, code int) {
	e.Message[fields] = append(e.Message[fields], message)
	e.ErrorCodes = append(e.ErrorCodes, code)
}
func (e FormErrors) Get(field string) string {
	errs := e.Message[field]
	if len(errs) == 0 {
		return ""
	}
	return errs[0]
}

type Form struct {
	url.Values
	Errors *FormErrors
}

func NewForm(form url.Values) *Form {
	errs := MakeNewError()
	return &Form{
		form,
		errs,
	}
}

func (f *Form) Required(field ...string) *Form {
	for _, field := range field {
		value := f.Get(field)
		if value == "" {
			f.Errors.Add(field, "Field is required", Required)
		}
	}
	return f
}

func (f *Form) MaxLength(field string, n int) *Form {
	value := f.Get(field)
	if value == "" {
		return f
	}
	if utf8.RuneCountInString(value) > n {
		f.Errors.Add(field, fmt.Sprintf("This field is too long(max is : %d)", n), MaxLength)
	}
	return f
}

func (f *Form) MinLength(field string, n int) *Form {
	value := f.Get(field)
	if value == "" {
		return f
	}
	if utf8.RuneCountInString(value) < n {
		f.Errors.Add(field, fmt.Sprintf("This field is too short(min is : %d)", n), MinLength)
	}
	return f
}

func (f *Form) Matches(field string, pattern *regexp.Regexp) *Form {
	value := f.Get(field)
	if value == "" {
		return f
	}
	if !pattern.MatchString(value) {
		f.Errors.Add(field, "This field is invalid", NoMatches)
	}
	return f
}

func (f *Form) PasswordConfirmCheck(password, confirmPassword string) *Form {
	valueConfirmPassword := f.Get(confirmPassword)
	valuePassword := f.Get(password)
	if valueConfirmPassword == "" {
		f.Errors.Add(confirmPassword, "Confirm Password Does not Match The Password", ConfirmPasswordDoesnotMatch)
		return f
	}
	if valuePassword != valueConfirmPassword {
		f.Errors.Add(confirmPassword, "Confirm Password Does not Match The Password", ConfirmPasswordDoesnotMatch)
		return f
	}
	return f
}

func (f *Form) Valid() bool {
	return len(f.Errors.ErrorCodes) == 0
}
