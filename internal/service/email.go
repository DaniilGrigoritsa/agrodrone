package service

import (
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"agrodrone/pkg/config"
	"agrodrone/pkg/email/smtp"
	"agrodrone/pkg/otp"
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

const (
	verificationLinkTmpl = "https://%s/api/verification?code=%s"
)

type SMTPSender interface {
	Send(input smtp.SendEmailInput) error
}

type emailVerificationTemplate struct {
	VerificationLink string
	Code             string
}

type passwordResetTemplate struct {
	Code string
}

type EmailService struct {
	sender   SMTPSender
	codeRepo CodeRepository
	userRepo UserRepository

	emailConfig config.EmailConfirmationConfig
}

func NewEmailService(s SMTPSender, emailConf config.EmailConfirmationConfig, codeRepo CodeRepository,
	userRepo UserRepository,
) *EmailService {
	return &EmailService{
		sender:      s,
		codeRepo:    codeRepo,
		emailConfig: emailConf,
		userRepo:    userRepo,
	}
}

func (s *EmailService) SendVerificationEmail(ctx context.Context, email string, userID uint64) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) || user.IsEmailVerified {
		log.Printf("internal error or user email already verified: %v", err)
		return
	}

	confirmCode, err := s.codeRepo.GetConfirmationCode(ctx, userID, string(models.CodePurposeEmail))
	if err != nil && !errors.Is(err, repository.ErrNotFound) { // Internal error
		log.Printf("failed to get confirmation code: %v", err)
		return
	}

	if err == nil && confirmCode.ExpiresAt.After(time.Now().UTC()) { // Code already exists and is not expired
		log.Printf("confirmation code already exists and is not expired")
		return
	}

	code := otp.GenerateOTPCode()
	codeTTL := s.emailConfig.EmailVerifCodeTTL

	err = s.codeRepo.SetConfirmationCode(ctx, &models.ConfirmationCode{
		UserID:    userID,
		Code:      code,
		Purpose:   models.CodePurposeEmail,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(codeTTL),
	})
	if err != nil {
		log.Printf("failed to set confirmation code: %v", err)
		return
	}

	templateInput := emailVerificationTemplate{
		VerificationLink: fmt.Sprintf(verificationLinkTmpl, s.emailConfig.Domain, code),
		Code:             code,
	}

	sendInput := smtp.SendEmailInput{
		Subject: s.emailConfig.EmailVerifMailSubject,
		To:      email,
	}

	if err := sendInput.GenerateBodyFromHTML(s.emailConfig.EmailVerifTemplate, templateInput); err != nil {
		log.Printf("failed to generate body from HTML: %v", err)

		if err := s.codeRepo.DeleteConfirmationCode(ctx, userID); err != nil {
			log.Printf("failed to delete confirmation code: %v", err)
		}

		return
	}

	err = s.sender.Send(sendInput)
	if err != nil {
		log.Printf("failed to send email: %v", err)

		if err := s.codeRepo.DeleteConfirmationCode(ctx, userID); err != nil {
			log.Printf("failed to delete confirmation code: %v", err)
		}

		return
	}
}

func (s *EmailService) SendPasswordResetEmail(ctx context.Context, email string, userID uint64) {
	confirmCode, err := s.codeRepo.GetConfirmationCode(ctx, userID, string(models.CodePurposePasswordReset))
	if err != nil && !errors.Is(err, repository.ErrNotFound) { // Internal error
		log.Printf("failed to get confirmation code: %v", err)
		return
	}

	if err == nil && confirmCode.ExpiresAt.After(time.Now().UTC()) { // Code already exists and is not expired
		log.Printf("confirmation code already exists and is not expired")
		return
	}

	code := otp.GenerateOTPCode()
	codeTTL := s.emailConfig.PasswordResetCodeTTL

	err = s.codeRepo.SetConfirmationCode(ctx, &models.ConfirmationCode{
		UserID:    userID,
		Code:      code,
		Purpose:   models.CodePurposePasswordReset,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(codeTTL),
	})
	if err != nil {
		log.Printf("failed to set confirmation code: %v", err)
		return
	}

	templateInput := passwordResetTemplate{
		Code: code,
	}

	sendInput := smtp.SendEmailInput{
		Subject: s.emailConfig.PasswordResetMailSubject,
		To:      email,
	}

	if err := sendInput.GenerateBodyFromHTML(s.emailConfig.PasswordResetTemplate, templateInput); err != nil {

		if err := s.codeRepo.DeleteConfirmationCode(ctx, userID); err != nil {
			log.Printf("failed to delete confirmation code: %v", err)
		}

		return
	}

	err = s.sender.Send(sendInput)
	if err != nil {

		if err := s.codeRepo.DeleteConfirmationCode(ctx, userID); err != nil {
			log.Printf("failed to delete confirmation code: %v", err)
		}

		return
	}
}
