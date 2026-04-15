package service

import (
	"agrodrone/api/gen/auth"
	"agrodrone/api/gen/users"
	"agrodrone/internal/models"
	"agrodrone/internal/repository"
	"agrodrone/internal/service/jwt"
	"agrodrone/internal/utils"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrPhoneOrEmailExists   = errors.New("such phone or email is already registered")
	ErrWrongPassword        = errors.New("wrong password")
	ErrWrongEmail           = errors.New("invalid credentials for email")
	ErrNotFound             = errors.New("resource not found")
	ErrEmailAlreadyVerified = errors.New("email already verified")
	ErrCodeExpired          = errors.New("code is expired")
	ErrWrongCode            = errors.New("code is wrong")
	ErrNotAuthorized        = errors.New("not authorized")
)

type UserRepository interface {
	DeleteUserByID(ctx context.Context, id uint64) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByPhone(ctx context.Context, phone string) (*models.User, error)
	GetUserByID(ctx context.Context, id uint64) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	ListUsers(ctx context.Context, limit, offset uint64) ([]*models.User, error)
	CreateContractor(ctx context.Context, tx pgx.Tx, contractor *models.Contractor) error
	GetContractorByID(ctx context.Context, id uint64) (*models.Contractor, error)
	UpdateContractor(ctx context.Context, contractor *models.Contractor) error
	DeleteContractorByID(ctx context.Context, id uint64) error
	ListContractors(ctx context.Context, limit, offset uint64) ([]*models.Contractor, error)
	ListOperators(ctx context.Context) ([]*models.User, error)
	CreateUserTx(ctx context.Context, tx pgx.Tx, user *models.User) error
	UpdateUserPassword(ctx context.Context, user *models.User) error
	GetUserByRefreshToken(ctx context.Context, refreshToken string) (*models.UserRefreshData, error)
	UpdateRefreshToken(ctx context.Context, userID uint64, refreshToken string, expiresAt time.Time) error
}

type CodeRepository interface {
	SetConfirmationCode(ctx context.Context, code *models.ConfirmationCode) error
	GetConfirmationCode(ctx context.Context, userID uint64, purpose string) (*models.ConfirmationCode, error)
	GetConfirmationCodeByCode(ctx context.Context, confirmationCode string) (*models.ConfirmationCode, error)
	DeleteConfirmationCode(ctx context.Context, userID uint64) error
}

type Database interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
}

type UserService struct {
	db           Database
	repo         UserRepository
	jwtManager   *jwt.JWTManager
	emailService *EmailService
	codeRepo     CodeRepository
}

func NewUserService(
	db Database,
	repo UserRepository,
	jwtManager *jwt.JWTManager,
	emailService *EmailService,
	codeRepo CodeRepository,
) *UserService {
	return &UserService{
		db:           db,
		repo:         repo,
		jwtManager:   jwtManager,
		emailService: emailService,
		codeRepo:     codeRepo,
	}
}

func (s *UserService) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error) {
	if req.UserRole == users.UserRole_MANAGER {
		return nil, errors.New("cannot register as manager")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Email:        req.GetEmail(),
		Phone:        req.GetPhone(),
		FirstName:    req.GetFirstName(),
		LastName:     req.GetLastName(),
		Surname:      req.GetSurname(),
		Role:         req.GetUserRole(),
		PasswordHash: string(hashedPassword),
	}

	tx, err := s.db.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err = s.repo.CreateUserTx(ctx, tx, user); err != nil {
		if errors.Is(err, repository.ErrUniqueViolation) {
			return nil, ErrPhoneOrEmailExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if contractor := req.GetContractor(); contractor != nil && req.UserRole == users.UserRole_CONTRACTOR {
		contractorModel := &models.Contractor{
			UserID:           user.ID,
			Organization:     contractor.GetOrganization(),
			OrganizationName: contractor.GetOrganizationName(),
			OrganizationType: contractor.GetOrganizationType(),
			INN:              contractor.GetInn(),
			KPP:              contractor.GetKpp(),
			CodeOKPO:         contractor.GetOkpoCode(),
			AddressUR:        contractor.GetAddressUr(),
			AddressFact:      contractor.GetAddressFact(),
		}

		if err := s.repo.CreateContractor(ctx, tx, contractorModel); err != nil {
			return nil, fmt.Errorf("failed to create contractor: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	s.emailService.SendVerificationEmail(ctx, user.Email, user.ID)

	return &auth.RegisterResponse{Message: "User registered successfully"}, nil
}

func (s *UserService) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrWrongEmail
		}

		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if !user.IsEmailVerified {
		return nil, errors.New("user email is not verified")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, ErrWrongPassword
		}

		return nil, fmt.Errorf("failed to compare hash and password: %w", err)
	}

	accessToken, err := s.jwtManager.Generate(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, expiresAt, err := s.jwtManager.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	if err := s.repo.UpdateRefreshToken(ctx, user.ID, refreshToken, expiresAt); err != nil {
		return nil, fmt.Errorf("failed to save refresh token: %w", err)
	}

	return &auth.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserRole:     user.Role,
		Id:           int32(user.ID),
	}, nil
}

func (s *UserService) RefreshToken(ctx context.Context, req *auth.RefreshTokenRequest) (*auth.RefreshTokenResponse, error) {
	rt, err := s.repo.GetUserByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if time.Now().UTC().After(rt.ExpiresAt) {
		return nil, errors.New("refresh token expired")
	}

	accessToken, err := s.jwtManager.Generate(rt.User)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshToken, expiresAt, err := s.jwtManager.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	if err := s.repo.UpdateRefreshToken(ctx, rt.User.ID, newRefreshToken, expiresAt); err != nil {
		return nil, fmt.Errorf("failed to update refresh token: %w", err)
	}

	return &auth.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *UserService) Verify(ctx context.Context, req *auth.VerifyTokenRequest) (*auth.VerifyTokenResponse, error) {
	claims, err := s.jwtManager.Verify(req.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to verify token: %w", err)
	}

	valid := false
	if err := claims.Valid(); err == nil {
		valid = true
	}

	return &auth.VerifyTokenResponse{Valid: valid, UserRole: claims.Role}, nil
}

func (s *UserService) Me(ctx context.Context) (*users.User, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	user, err := s.repo.GetUserByID(ctx, claims.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return convertUserToProto(user), nil
}

func (s *UserService) GetUser(ctx context.Context, req *users.GetUserRequest) (*users.User, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role != users.UserRole_MANAGER && claims.ID != uint64(req.GetId()) {
		return nil, status.Error(codes.PermissionDenied, "not authorized")
	}

	user, err := s.repo.GetUserByID(ctx, uint64(req.GetId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return convertUserToProto(user), nil
}

func (s *UserService) GetUserByPhone(ctx context.Context, req *users.GetUserByPhoneRequest) (*users.User, error) {
	user, err := s.repo.GetUserByPhone(ctx, req.GetPhone())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by phone: %w", err)
	}

	return convertUserToProto(user), nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, req *users.GetUserByEmailRequest) (*users.User, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.GetEmail())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return convertUserToProto(user), nil
}

func (s *UserService) UpdateUser(ctx context.Context, req *users.UpdateUserRequest) (*users.User, error) {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role != users.UserRole_MANAGER && claims.ID != uint64(req.GetId()) {
		return nil, status.Error(codes.PermissionDenied, "not authorized")
	}

	user, err := s.repo.GetUserByID(ctx, uint64(req.GetId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if req.GetEmail() != "" && req.GetEmail() != user.Email {
		existingUser, err := s.repo.GetUserByEmail(ctx, req.GetEmail())
		if err == nil && existingUser != nil {
			return nil, ErrPhoneOrEmailExists
		}

		user.Email = req.GetEmail()
		user.IsEmailVerified = false

		s.emailService.SendVerificationEmail(ctx, user.Email, user.ID)
	}

	if req.GetPhone() != "" && req.GetPhone() != user.Phone {
		existingUser, err := s.repo.GetUserByPhone(ctx, req.GetPhone())
		if err == nil && existingUser != nil {
			return nil, ErrPhoneOrEmailExists
		}

		// TODO: add phone verification thru sms
		user.Phone = req.GetPhone()
	}

	if req.GetFirstName() != "" {
		user.FirstName = req.GetFirstName()
	}
	if req.GetLastName() != "" {
		user.LastName = req.GetLastName()
	}
	if req.GetSurname() != "" {
		user.Surname = req.GetSurname()
	}

	err = s.repo.UpdateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return convertUserToProto(user), nil
}

func (s *UserService) DeleteUser(ctx context.Context, req *users.DeleteUserRequest) error {
	claims, err := utils.ExtractUserClaims(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	if claims.Role != users.UserRole_MANAGER && claims.ID != uint64(req.GetId()) {
		return status.Error(codes.PermissionDenied, "not authorized")
	}

	err = s.repo.DeleteUserByID(ctx, uint64(req.GetId()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (s *UserService) ListUsers(ctx context.Context, req *users.ListUsersRequest) (*users.ListUsersResponse, error) {
	page := uint64(req.GetPage())
	limit := uint64(req.GetLimit())

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit

	usersList, err := s.repo.ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	var pbUsers []*users.User
	for _, user := range usersList {
		pbUsers = append(pbUsers, convertUserToProto(user))
	}

	return &users.ListUsersResponse{Users: pbUsers}, nil
}

func (s *UserService) ListOperators(ctx context.Context, req *users.ListOperatorsRequest) (*users.ListOperatorsResponse, error) {
	usersList, err := s.repo.ListOperators(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list operators: %w", err)
	}

	var pbUsers []*users.User
	for _, user := range usersList {
		pbUsers = append(pbUsers, convertUserToProto(user))
	}

	return &users.ListOperatorsResponse{Users: pbUsers}, nil
}

func (s *UserService) VerifyEmail(ctx context.Context, req *users.VerifyEmailRequest) error {
	code, err := s.codeRepo.GetConfirmationCodeByCode(ctx, req.Code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}

		return fmt.Errorf("failed to get confirmation code: %w", err)
	}

	user, err := s.repo.GetUserByID(ctx, code.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	if user.IsEmailVerified {
		return ErrEmailAlreadyVerified
	}

	if code.ExpiresAt.Before(time.Now().UTC()) {
		return ErrCodeExpired
	}

	if code.Code != req.Code {
		return ErrWrongCode
	}

	user.IsEmailVerified = true
	err = s.repo.UpdateUser(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to delete confirmation code: %w", err)
	}

	err = s.codeRepo.DeleteConfirmationCode(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *UserService) SendEmailVerificationCode(ctx context.Context, req *users.SendEmailVerificationCodeRequest) error {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return fmt.Errorf("failed to get user by id: %w", err)
	}

	if user.IsEmailVerified {
		return ErrEmailAlreadyVerified
	}

	s.emailService.SendVerificationEmail(ctx, user.Email, user.ID)

	return nil
}

func (s *UserService) SendPasswordResetCode(ctx context.Context, req *auth.ForgotPasswordRequest) (*auth.ForgotPasswordResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrWrongEmail
		}

		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	s.emailService.SendPasswordResetEmail(ctx, user.Email, user.ID)

	return &auth.ForgotPasswordResponse{
		Message: "If an account with this email exists, an OTP has been sent.",
	}, nil
}

func (s *UserService) VerifyPasswordResetCode(ctx context.Context, req *auth.ResetPasswordRequest) error {
	user, err := s.repo.GetUserByEmail(ctx, req.GetEmail())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrWrongEmail
		}

		return fmt.Errorf("failed to get user by email: %w", err)
	}

	code, err := s.codeRepo.GetConfirmationCode(ctx, user.ID, string(models.CodePurposePasswordReset))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}

		return fmt.Errorf("failed to get confirmation code: %w", err)
	}

	if code.ExpiresAt.Before(time.Now().UTC()) {
		return ErrCodeExpired
	}

	if code.Code != req.Code {
		return ErrWrongCode
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.GetNewPassword()), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to generate password hash: %w", err)
	}

	user.PasswordHash = string(hashedPassword)

	err = s.repo.UpdateUserPassword(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to update user password: %w", err)
	}

	err = s.codeRepo.DeleteConfirmationCode(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("failed to delete confirmation code: %w", err)
	}

	return nil
}

func convertUserToProto(user *models.User) *users.User {
	return &users.User{
		Id:        int64(user.ID),
		Email:     user.Email,
		Phone:     user.Phone,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Surname:   user.Surname,
		UserRole:  user.Role,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}
