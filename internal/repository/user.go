package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"errors"
	"time"

	pb "agrodrone/api/gen/users"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository struct {
	db *database.Database
}

func NewUserReposiroty(db *database.Database) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUserTx(ctx context.Context, tx pgx.Tx, user *models.User) error {
	query, args, err := sq.Insert("users").
		Columns("email", "phone", "user_role", "first_name", "last_name", "surname").
		Values(user.Email, user.Phone, user.Role, user.FirstName, user.LastName, user.Surname).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	if err := tx.QueryRow(ctx, query, args...).Scan(&user.ID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return ErrUniqueViolation
		}
		return err
	}

	query, args, err = sq.Insert("auth_secrets").
		Columns("user_id", "password_hash").
		Values(user.ID, user.PasswordHash).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) DeleteUserByID(ctx context.Context, id uint64) error {
	tx, err := r.db.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			err = tx.Commit(ctx)
		}
	}()

	query, args, err := sq.Delete("users").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	query, args, err = sq.Delete("auth_secrets").
		Where(sq.Eq{"user_id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) GetUserByPhone(ctx context.Context, phone string) (*models.User, error) {
	query, args, err := sq.Select("id", "email", "phone", "user_role", "first_name", "last_name", "surname", "created_at").
		From("users").
		Where(sq.Eq{"phone": phone}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var user models.User
	var userRole string

	err = row.Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&userRole,
		&user.FirstName,
		&user.LastName,
		&user.Surname,
		&user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	user.Role = pb.UserRole(pb.UserRole_value[userRole])

	query, args, err = sq.Select("password_hash").
		From("auth_secrets").
		Where(sq.Eq{"user_id": user.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row = r.db.Pool.QueryRow(ctx, query, args...)

	err = row.Scan(&user.PasswordHash)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query, args, err := sq.Select("id", "email", "phone", "user_role", "first_name", "last_name", "surname", "email_verified", "created_at").
		From("users").
		Where(sq.Eq{"email": email}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var user models.User
	var userRole string

	err = row.Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&userRole,
		&user.FirstName,
		&user.LastName,
		&user.Surname,
		&user.IsEmailVerified,
		&user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	user.Role = pb.UserRole(pb.UserRole_value[userRole])

	query, args, err = sq.Select("password_hash").
		From("auth_secrets").
		Where(sq.Eq{"user_id": user.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row = r.db.Pool.QueryRow(ctx, query, args...)

	err = row.Scan(&user.PasswordHash)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uint64) (*models.User, error) {
	query, args, err := sq.Select("id", "email", "phone", "user_role", "first_name", "last_name", "surname", "created_at").
		From("users").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var user models.User
	var userRole string

	err = row.Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&userRole,
		&user.FirstName,
		&user.LastName,
		&user.Surname,
		&user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	user.Role = pb.UserRole(pb.UserRole_value[userRole])

	query, args, err = sq.Select("password_hash").
		From("auth_secrets").
		Where(sq.Eq{"user_id": user.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row = r.db.Pool.QueryRow(ctx, query, args...)

	err = row.Scan(&user.PasswordHash)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query, args, err := sq.Update("users").
		Set("email", user.Email).
		Set("phone", user.Phone).
		Set("user_role", user.Role).
		Set("first_name", user.FirstName).
		Set("last_name", user.LastName).
		Set("email_verified", user.IsEmailVerified).
		Set("surname", user.Surname).
		Where(sq.Eq{"id": user.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *UserRepository) ListUsers(ctx context.Context, limit, offset uint64) ([]*models.User, error) {
	query, args, err := sq.Select("id", "email", "phone", "user_role", "first_name", "last_name", "surname", "created_at").
		From("users").
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	defer rows.Close()

	var users []*models.User

	for rows.Next() {
		var user models.User
		var userRole string
		err = rows.Scan(
			&user.ID,
			&user.Email,
			&user.Phone,
			&userRole,
			&user.FirstName,
			&user.LastName,
			&user.Surname,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		user.Role = pb.UserRole(pb.UserRole_value[userRole])
		users = append(users, &user)
	}

	return users, nil
}

func (r *UserRepository) ListOperators(ctx context.Context) ([]*models.User, error) {
	query, args, err := sq.Select("id", "email", "phone", "user_role", "first_name", "last_name", "surname", "created_at").
		From("users").
		Where(sq.Eq{"user_role": "OPERATOR"}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User

	for rows.Next() {
		var user models.User
		var userRole string
		err = rows.Scan(
			&user.ID,
			&user.Email,
			&user.Phone,
			&userRole,
			&user.FirstName,
			&user.LastName,
			&user.Surname,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		user.Role = pb.UserRole(pb.UserRole_value[userRole])
		users = append(users, &user)
	}

	return users, nil
}

func (r *UserRepository) CreateContractor(ctx context.Context, tx pgx.Tx, contractor *models.Contractor) error {
	query, args, err := sq.Insert("contractors").
		Columns("id", "organization", "organization_name", "organization_type", "INN", "KPP", "OKPO_code", "address_ur", "address_fact").
		Values(
			contractor.UserID,
			contractor.Organization,
			contractor.OrganizationName,
			contractor.OrganizationType,
			contractor.INN,
			contractor.KPP,
			contractor.CodeOKPO,
			contractor.AddressUR,
			contractor.AddressFact,
		).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) GetContractorByID(ctx context.Context, id uint64) (*models.Contractor, error) {
	query, args, err := sq.Select("id", "organization", "organization_name", "organization_type", "INN", "KPP", "OKPO_code", "address_ur", "address_fact").
		From("contractors").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var contractor models.Contractor

	err = row.Scan(
		&contractor.UserID,
		&contractor.Organization,
		&contractor.OrganizationName,
		&contractor.OrganizationType,
		&contractor.INN,
		&contractor.KPP,
		&contractor.CodeOKPO,
		&contractor.AddressUR,
		&contractor.AddressFact,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &contractor, nil
}

func (r *UserRepository) UpdateContractor(ctx context.Context, contractor *models.Contractor) error {
	query, args, err := sq.Update("contractors").
		Set("organization", contractor.Organization).
		Set("organization_name", contractor.OrganizationName).
		Set("organization_type", contractor.OrganizationType).
		Set("INN", contractor.INN).
		Set("KPP", contractor.KPP).
		Set("OKPO_code", contractor.CodeOKPO).
		Set("address_ur", contractor.AddressUR).
		Set("address_fact", contractor.AddressFact).
		Where(sq.Eq{"id": contractor.UserID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *UserRepository) DeleteContractorByID(ctx context.Context, id uint64) error {
	query, args, err := sq.Delete("contractors").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *UserRepository) ListContractors(ctx context.Context, limit, offset uint64) ([]*models.Contractor, error) {
	query, args, err := sq.Select("id", "organization", "organization_name", "organization_type", "INN", "KPP", "OKPO_code", "address_ur", "address_fact").
		From("contractors").
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}
	defer rows.Close()

	var contractors []*models.Contractor

	for rows.Next() {
		var contractor models.Contractor
		err = rows.Scan(
			&contractor.UserID,
			&contractor.Organization,
			&contractor.OrganizationName,
			&contractor.OrganizationType,
			&contractor.INN,
			&contractor.KPP,
			&contractor.CodeOKPO,
			&contractor.AddressUR,
			&contractor.AddressFact,
		)
		if err != nil {
			return nil, err
		}
		contractors = append(contractors, &contractor)
	}

	return contractors, nil
}

func (r *UserRepository) UpdateUserPassword(ctx context.Context, user *models.User) error {
	query, args, err := sq.Update("auth_secrets").
		Set("password_hash", user.PasswordHash).
		Where(sq.Eq{"user_id": user.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) GetUserByRefreshToken(ctx context.Context, refreshToken string) (*models.UserRefreshData, error) {
	query, args, err := sq.Select(
		"u.id",
		"u.email",
		"u.user_role",
		"t.expires_at",
	).
		From("users u").
		Join("user_refresh_tokens t ON u.id = t.user_id").
		Where(sq.Eq{"t.token": refreshToken}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var (
		user      models.User
		userRole  string
		expiresAt time.Time
	)

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&user.ID,
		&user.Email,
		&userRole,
		&expiresAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	user.Role = pb.UserRole(pb.UserRole_value[userRole])

	return &models.UserRefreshData{
		User:      &user,
		ExpiresAt: expiresAt,
	}, nil
}

func (r *UserRepository) UpdateRefreshToken(ctx context.Context, userID uint64, refreshToken string, expiresAt time.Time) error {
	query, args, err := sq.Insert("user_refresh_tokens").
		Columns("user_id", "token", "expires_at").
		Values(userID, refreshToken, expiresAt).
		Suffix("ON CONFLICT (user_id) DO UPDATE SET token = EXCLUDED.token, expires_at = EXCLUDED.expires_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	return err
}
