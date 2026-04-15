package config

import (
	"errors"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

var (
	ErrEmptyConfig = errors.New("config is empty")
)

const MaxRecvMsgSize = 100 * 1024 * 1024

type (
	SMTPConfig struct {
		Mail     string `env:"SMTP_MAIL"`
		Host     string `env:"SMTP_HOST"`
		Port     int    `env:"SMTP_PORT"`
		Password string `env:"SMTP_PASSWORD"`
	}

	EmailConfirmationConfig struct {
		EmailVerifMailSubject string `env:"EMAIL_VERIF_MAIL_SUBJECT"`
		EmailVerifTemplate    string `env:"EMAIL_VERIF_TEMPLATE"`

		PasswordResetMailSubject string `env:"PASSWORD_RESET_MAIL_SUBJECT"`
		PasswordResetTemplate    string `env:"PASSWORD_RESET_TEMPLATE"`

		EmailVerifCodeTTL    time.Duration `env:"EMAIL_VERIF_CODE_TTL"`
		PasswordResetCodeTTL time.Duration `env:"PASSWORD_RESET_CODE_TTL"`

		Domain string `env:"DOMAIN"`
	}

	JWTConfig struct {
		AccessTokenDuration  time.Duration `env:"ACCESS_TOKEN_DURATION"`
		RefreshTokenDuration time.Duration `env:"REFRESH_TOKEN_DURATION"`
		JwtSecret            string        `env:"JWT_SECRET"`
	}

	AnalyticsConfig struct {
		Host string `env:"ANALYTICS_HOST"`
		Port string `env:"ANALYTICS_PORT"`
	}

	ObjectStorageConfig struct {
		BaseEndpoint string `env:"AWS_BASE_ENDPOINT"`
		AccessKey    string `env:"AWS_ACCESS_KEY_ID"`
		SecretKey    string `env:"AWS_SECRET_ACCESS_KEY"`
	}

	DroneDonfig struct {
		BucketName string `env:"DRONE_BUCKET_NAME"`
	}

	Config struct {
		GrpcPort string `env:"GRPC_PORT"`
		HttpPort string `env:"HTTP_PORT"`

		JWT               JWTConfig
		SMTP              SMTPConfig
		EmailConfirmation EmailConfirmationConfig
		Analytics         AnalyticsConfig
		ObjectStorage     ObjectStorageConfig
		Drone             DroneDonfig
	}
)

func LoadConfig() (*Config, error) {
	var (
		cfg Config
	)

	_ = cleanenv.ReadConfig(".env", &cfg)
	_ = cleanenv.ReadEnv(&cfg)

	if cfg == (Config{}) {
		return nil, ErrEmptyConfig
	}

	return &cfg, nil
}
