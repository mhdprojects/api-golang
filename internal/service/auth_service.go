package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"mhdprojects.com/go-backend-projects/internal/model"
	"mhdprojects.com/go-backend-projects/internal/repository"
)

type AuthService interface {
	Register(name, email, password string) (*model.User, error)
	Login(email, password string) (string, string, *model.User, error)
	Refresh(refreshToken string) (string, string, error) // return new AT, RT
	Logout(token string) error
}

type authService struct {
	userRepo   repository.UserRepository
	blacklist  repository.BlacklistRepository
	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func (s *authService) Logout(token string) error {
	tok, _ := jwt.Parse(token, func(t *jwt.Token) (any, error) { return s.jwtSecret, nil })
	if claims, ok := tok.Claims.(jwt.MapClaims); ok {
		if exp, ok := claims["exp"].(float64); ok {
			return s.blacklist.Add(token, time.Unix(int64(exp), 0))
		}
	}
	return nil
}

func (s *authService) Refresh(refreshToken string) (string, string, error) {
	tok, err := jwt.Parse(refreshToken, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return s.jwtSecret, nil
	})
	if err != nil || !tok.Valid {
		return "", "", errors.New("invalid refresh token")
	}

	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok || claims["typ"] != "refresh" {
		return "", "", errors.New("invalid refresh token")
	}

	uid := uint(claims["sub"].(float64))
	u, err := s.userRepo.FindByID(uid)
	if err != nil {
		return "", "", err
	}

	return s.generateTokens(u)
}

func NewAuthService(ur repository.UserRepository, br repository.BlacklistRepository,
	secret string, atMin int, rtHours int) AuthService {
	return &authService{
		userRepo:   ur,
		blacklist:  br,
		jwtSecret:  []byte(secret),
		accessTTL:  time.Duration(atMin) * time.Minute,
		refreshTTL: time.Duration(rtHours) * time.Hour,
	}
}

func (s *authService) Register(name, email, password string) (*model.User, error) {
	if name == "" || email == "" || password == "" {
		return nil, errors.New("name, email, and password are required")
	}
	// cek duplikat email (opsional: tangani gorm.ErrRecordNotFound)
	if _, err := s.userRepo.FindByEmail(email); err == nil {
		return nil, errors.New("email already registered")
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	u := &model.User{Name: name, Email: email, Password: string(hash)}
	if err := s.userRepo.Create(u); err != nil {
		return nil, err
	}
	u.Password = "" // jangan bocor
	return u, nil
}

func (s *authService) Login(email, password string) (string, string, *model.User, error) {
	u, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", "", nil, errors.New("invalid email or password")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		return "", "", nil, errors.New("invalid email or password")
	}

	at, rt, err := s.generateTokens(u)
	if err != nil {
		return "", "", nil, err
	}
	u.Password = ""
	return at, rt, u, nil
}

func (s *authService) generateTokens(u *model.User) (string, string, error) {
	now := time.Now()

	// Access Token
	atClaims := jwt.MapClaims{
		"sub": u.ID, "email": u.Email, "name": u.Name,
		"exp": now.Add(s.accessTTL).Unix(), "iat": now.Unix(),
	}
	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	accessToken, err := at.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", err
	}

	// Refresh Token
	rtClaims := jwt.MapClaims{
		"sub": u.ID, "typ": "refresh",
		"exp": now.Add(s.refreshTTL).Unix(), "iat": now.Unix(),
	}
	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)
	refreshToken, err := rt.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}
