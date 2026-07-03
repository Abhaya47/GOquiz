package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/abhaya47/quizapp/internal/models"
	"github.com/abhaya47/quizapp/internal/ierrors"
	"github.com/golang-jwt/jwt"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)


func Register(ctx context.Context, pool *pgxpool.Pool, user *models.User) error {
	PasswordHash, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	user.PasswordHash = string(PasswordHash)
	if err != nil {
		return fmt.Errorf("register: could'nt hash password: %w", err)
	}
	p, err := pool.Exec(ctx, "INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) ", user.Name, user.Email, user.PasswordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ierrors.ErrEmailTaken
		}
		return fmt.Errorf("register: couldn't insert user: %w", err)
	}
	_ = p
	return nil
}

func Login(ctx context.Context, pool *pgxpool.Pool, user *models.User, JWTSecret string) (string, error) {
	var dbUser models.User
	err := pool.QueryRow(ctx, "SELECT id, email, password_hash from users where email = $1", user.Email).Scan(&dbUser.ID, &dbUser.Email, &dbUser.PasswordHash)
	if err != nil {
		return "", fmt.Errorf("login: failed to find user: %w", err)
	}
	err = bcrypt.CompareHashAndPassword([]byte(dbUser.PasswordHash), []byte(user.PasswordHash))
	if err != nil {
		return "", fmt.Errorf("login: password doesn't match: %w", err)
	}
	claims := jwt.MapClaims{
		"user_id": dbUser.ID,
		"email":   dbUser.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(JWTSecret))
	if err != nil {
		return "", fmt.Errorf("login: something went wrong while signing: %w", err)
	}
	return tokenString, nil
}
