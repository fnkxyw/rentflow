package auth

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"rentflow/backend/pkg/middleware"
)

var emailRE = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
	Phone    string
	Role     string
}

type Service interface {
	Register(ctx context.Context, in RegisterInput) (*TokenPair, error)
	Login(ctx context.Context, email, password string) (*TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
}

type service struct {
	repo       Repository
	jwtSecret  string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewService(repo Repository, jwtSecret string, accessTTL, refreshTTL time.Duration) Service {
	return &service{
		repo:       repo,
		jwtSecret:  jwtSecret,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

var validRoles = map[string]bool{"landlord": true, "tenant": true}

func (s *service) Register(ctx context.Context, in RegisterInput) (*TokenPair, error) {
	if !emailRE.MatchString(in.Email) {
		return nil, status.Error(codes.InvalidArgument, "invalid email format")
	}
	if len(in.Password) < 8 {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 8 characters")
	}
	if !validRoles[in.Role] {
		return nil, status.Error(codes.InvalidArgument, "role must be landlord or tenant")
	}

	existing, err := s.repo.FindUserByEmail(ctx, in.Email)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if existing != nil {
		return nil, status.Error(codes.AlreadyExists, "email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	u := &User{
		Email:        in.Email,
		Phone:        in.Phone,
		FullName:     in.FullName,
		PasswordHash: string(hash),
		Role:         in.Role,
	}
	if err := s.repo.InsertUser(ctx, u); err != nil {
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	created, err := s.repo.FindUserByEmail(ctx, in.Email)
	if err != nil || created == nil {
		return nil, status.Error(codes.Internal, "failed to retrieve user after creation")
	}
	return s.generatePair(created.ID, created.Role)
}

func (s *service) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	u, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if u == nil {
		return nil, status.Error(codes.NotFound, "invalid email or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, status.Error(codes.NotFound, "invalid email or password")
	}
	return s.generatePair(u.ID, u.Role)
}

func (s *service) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims := &middleware.Claims{}
	token, err := jwt.ParseWithClaims(refreshToken, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid || claims.TokenType != "refresh" {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired refresh token")
	}
	return s.generatePair(claims.UserID, claims.Role)
}

func (s *service) generatePair(userID, role string) (*TokenPair, error) {
	now := time.Now()

	accessClaims := &middleware.Claims{
		UserID:    userID,
		Role:      role,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to sign access token")
	}

	refreshClaims := &middleware.Claims{
		UserID:    userID,
		Role:      role,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to sign refresh token")
	}

	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}
