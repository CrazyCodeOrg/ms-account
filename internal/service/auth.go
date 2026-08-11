package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/CrazyCodeOrg/ms-account/internal/config"
	"github.com/CrazyCodeOrg/ms-account/internal/storage"
	"github.com/CrazyCodeOrg/ms-account/internal/storage/db"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	storage   *storage.Storage
	jwtConfig config.JWTConfig
}

func NewAuthService(storage *storage.Storage, config config.JWTConfig) *AuthService {
	return &AuthService{
		storage:   storage,
		jwtConfig: config,
	}
}

func (s *AuthService) Register(ctx context.Context, username string, email string, password string) (string, string, string, error) {
	password_hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", "", "", err
	}

	var user_id pgtype.UUID

	err = s.storage.WithinTransaction(ctx, func(q *db.Queries) error {
		cred, err := q.CreateUser(ctx, db.CreateUserParams{
			Username:     username,
			Email:        email,
			PasswordHash: string(password_hash),
		})
		if err != nil {
			return err
		}

		err = q.CreateProfile(ctx, cred.ID)
		if err != nil {
			return err
		}

		user_id = cred.ID
		return nil
	})
	if err != nil {
		return "", "", "", err
	}

	id, err := uuid.FromBytes(user_id.Bytes[:])
	if err != nil {
		return "", "", "", err
	}

	access_token, refresh_token, err := s.generateTokenPair(id.String())
	if err != nil {
		return "", "", "", err
	}

	refresh_token_hash := sha256.Sum256([]byte(refresh_token))
	expires_at := time.Now().Add(s.jwtConfig.RefreshTokenTTL)

	_, err = s.storage.Queries.CreateSession(ctx, db.CreateSessionParams{
		UserID:           user_id,
		RefreshTokenHash: hex.EncodeToString(refresh_token_hash[:]),
		ExpiresAt: pgtype.Timestamptz{
			Time:  expires_at,
			Valid: true,
		},
		//TODO: Доделать передачу пользовательских данных браузера
		UserAgent: "",
		IpAddress: "",
	})
	if err != nil {
		return "", "", "", err
	}

	return access_token, refresh_token, id.String(), nil
}

func (s *AuthService) Login(ctx context.Context, login string, password string) (string, string, string, error) {
	cred, err := s.storage.Queries.GetCredentialsByLogin(ctx, login)
	if err != nil {
		return "", "", "", errors.New("Invalid Credentials")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(cred.PasswordHash), []byte(password)); err != nil {
		return "", "", "", errors.New("Invalid Credentials")
	}

	user_id := uuid.UUID(cred.ID.Bytes).String()
	access_token, refresh_token, err := s.generateTokenPair(user_id)
	if err != nil {
		return "", "", "", err
	}

	refresh_token_hash := sha256.Sum256([]byte(refresh_token))
	expires_at := time.Now().Add(s.jwtConfig.RefreshTokenTTL)

	_, err = s.storage.Queries.CreateSession(ctx, db.CreateSessionParams{
		UserID:           cred.ID,
		RefreshTokenHash: hex.EncodeToString(refresh_token_hash[:]),
		ExpiresAt: pgtype.Timestamptz{
			Time:  expires_at,
			Valid: true,
		},
		//TODO: Доделать передачу пользовательских данных браузера
		UserAgent: "",
		IpAddress: "",
	})
	if err != nil {
		return "", "", "", err
	}

	return access_token, refresh_token, user_id, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refresh_token string) (string, string, string, error) {
	refreshTokenHash := sha256.Sum256([]byte(refresh_token))
	session, err := s.storage.Queries.GetSessionByHash(ctx, hex.EncodeToString(refreshTokenHash[:]))
	if err != nil {
		return "", "", "", errors.New("Invalid Credentials")
	}
	if session.ExpiresAt.Time.Before(time.Now()) {
		return "", "", "", errors.New("The token has expired")
	}

	user_id := uuid.UUID(session.UserID.Bytes).String()

	new_access_token, new_refresh_token, err := s.generateTokenPair(user_id)
	if err != nil {
		return "", "", "", err
	}

	refresh_token_hash := sha256.Sum256([]byte(new_refresh_token))
	expires_at := time.Now().Add(s.jwtConfig.RefreshTokenTTL)

	_, err = s.storage.Queries.CreateSession(ctx, db.CreateSessionParams{
		UserID:           session.UserID,
		RefreshTokenHash: hex.EncodeToString(refresh_token_hash[:]),
		ExpiresAt: pgtype.Timestamptz{
			Time:  expires_at,
			Valid: true,
		},
		//TODO: Доделать передачу пользовательских данных браузера
		UserAgent: "",
		IpAddress: "",
	})
	if err != nil {
		return "", "", "", err
	}

	_ = s.storage.Queries.DeleteSession(ctx, session.RefreshTokenHash)

	return new_access_token, new_refresh_token, user_id, nil
}

func (s *AuthService) generateTokenPair(userId string) (string, string, error) {
	access_claims := jwt.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(s.jwtConfig.AccessTokenTTL).Unix(),
	}
	access_token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, access_claims).SignedString([]byte(s.jwtConfig.Key))
	if err != nil {
		return "", "", err
	}

	expires_at := time.Now().Add(s.jwtConfig.RefreshTokenTTL)
	refresh_claims := jwt.MapClaims{
		"user_id": userId,
		"exp":     expires_at.Unix(),
	}
	refresh_token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refresh_claims).SignedString([]byte(s.jwtConfig.Key))
	if err != nil {
		return "", "", err
	}

	return access_token, refresh_token, nil
}
