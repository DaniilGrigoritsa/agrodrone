package models

import "time"

type CodePurpose string

const (
	CodePurposeEmail         CodePurpose = "email_verification"
	CodePurposePasswordReset CodePurpose = "password_reset"
)

type SendVerificationEmailInput struct {
	UserName string
	Email    string
	Code     string
}

type ConfirmationCode struct {
	UserID    uint64
	Code      string
	Purpose   CodePurpose
	ExpiresAt time.Time
	CreatedAt time.Time
}
