package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"city-generator/internal/model"
	"city-generator/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidCredentials 用户名或密码错误
var ErrInvalidCredentials = errors.New("用户名或密码错误")

// AuthService 认证业务：注册、登录、令牌校验
type AuthService struct {
	userRepo *repository.UserRepo
	secret   string
	expire   time.Duration
	issuer   string
}

func NewAuthService(userRepo *repository.UserRepo, secret string, expireHours int, issuer string) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		secret:   secret,
		expire:   time.Duration(expireHours) * time.Hour,
		issuer:   issuer,
	}
}

// Register 注册：哈希密码后落库
func (s *AuthService) Register(username, password, nickname string) (*model.User, error) {
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(password) < 6 {
		return nil, errors.New("用户名需≥3位，密码需≥6位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}
	u := &model.User{Username: username, Nickname: nickname}
	u.SetPassword(string(hash))
	if err := s.userRepo.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

// Login 登录：校验密码并签发 JWT
func (s *AuthService) Login(username, password string) (string, *model.User, error) {
	u, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}
	token, err := s.issueToken(u)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}

func (s *AuthService) issueToken(u *model.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"uid":  u.ID,
		"name": u.Username,
		"exp":  now.Add(s.expire).Unix(),
		"iat":  now.Unix(),
		"iss":  s.issuer,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(s.secret))
}

// ParseToken 解析 JWT 并返回用户ID与用户名。
// 当前实现只依赖签名和令牌中的身份字段，未完成签发方与用户生命周期校验。
func (s *AuthService) ParseToken(tokenStr string) (uint, string, error) {
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("签名算法不匹配")
		}
		return []byte(s.secret), nil
	})
	if err != nil {
		return 0, "", err
	}
	v, ok := claims["uid"]
	if !ok {
		return 0, "", errors.New("令牌缺少用户标识")
	}
	name, _ := claims["name"].(string)
	switch id := v.(type) {
	case float64:
		return uint(id), name, nil
	default:
		return 0, "", errors.New("令牌用户标识无效")
	}
}
