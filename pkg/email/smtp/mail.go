package smtp

import (
	"agrodrone/pkg/email"
	"bytes"
	"errors"
	"fmt"
	"html/template"
)

var (
	ErrSMTPEmptyTo        = errors.New("empty to address")
	ErrSMTPEmptyMail      = errors.New("empty subject or body")
	ErrSMTPInvalidToEmail = errors.New("invalid to email")
	ErrEmailFormat        = errors.New("wrong email format")
)

type SendEmailInput struct {
	To      string
	Subject string
	Body    string
}

func (e *SendEmailInput) GenerateBodyFromHTML(templateFileName string, data interface{}) error {
	t, err := template.ParseFiles(templateFileName)
	if err != nil {
		return fmt.Errorf("failed to parse file %s:%w", templateFileName, err)
	}

	buf := new(bytes.Buffer)
	if err = t.Execute(buf, data); err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	e.Body = buf.String()

	return nil
}

func (e *SendEmailInput) Validate() error {
	if e.To == "" {
		return ErrSMTPEmptyTo
	}

	if e.Subject == "" || e.Body == "" {
		return ErrSMTPEmptyMail
	}

	if !email.IsValid(e.To) {
		return ErrSMTPInvalidToEmail
	}

	return nil
}
