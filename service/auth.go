package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/SenSei-xio/go-ws-chat/model"
	"github.com/SenSei-xio/go-ws-chat/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrBadPassword = errors.New("用户名或密码错误")
	ErrBadToken    = errors.New("token 无效或已过期")
)

// AuthService 负责注册、登录、签发和解析 token。
type AuthService struct {
	users  *repository.UserStore
	secret []byte
}

func NewAuthService(users *repository.UserStore, secret string) *AuthService {
	return &AuthService{users: users, secret: []byte(secret)}
}

// Register 注册新用户。密码用 bcrypt 哈希后存，明文绝不落库。
func (a *AuthService) Register(username, password string) (*model.User, error) {
	if len(username) < 2 || len(password) < 6 {
		return nil, errors.New("用户名至少 2 位，密码至少 6 位")
	}
	// bcrypt.DefaultCost = 10，每次哈希约 50~80ms，故意慢，防暴力破解
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return a.users.Create(username, string(hash))
}

// Login 校验密码并签发 JWT。
func (a *AuthService) Login(username, password string) (string, error) {
	u, err := a.users.FindByName(username)
	if err != nil {
		// 故意返回同一个错误 —— 不泄露「用户存在但密码错」vs「用户不存在」
		return "", ErrBadPassword
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", ErrBadPassword
	}
	return a.IssueToken(u)
}

// IssueToken 签发 24 小时有效的 JWT。
func (a *AuthService) IssueToken(u *model.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"name": u.Username,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.secret)
}

// ParseToken 校验签名和过期时间，返回用户 ID。
func (a *AuthService) ParseToken(tokenStr string) (int64, string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		// 必须校验算法，否则攻击者可以把 alg 改成 none 绕过签名
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrBadToken
		}
		return a.secret, nil
	})
	if err != nil || !token.Valid {
		return 0, "", ErrBadToken
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, "", ErrBadToken
	}
	sub, ok := claims["sub"].(float64) // JSON 数字一律解析成 float64
	if !ok {
		return 0, "", ErrBadToken
	}
	name, _ := claims["name"].(string)
	return int64(sub), name, nil
}
