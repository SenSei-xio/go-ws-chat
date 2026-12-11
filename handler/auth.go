package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/SenSei-xio/go-ws-chat/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Register  POST /register  {"username":"x","password":"y"}
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeErr(w, http.StatusBadRequest, "请求体不是合法 JSON")
		return
	}
	u, err := h.auth.Register(c.Username, c.Password)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id": u.ID, "username": u.Username,
	})
}

// Login  POST /login  {"username":"x","password":"y"} -> {"token":"..."}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeErr(w, http.StatusBadRequest, "请求体不是合法 JSON")
		return
	}
	token, err := h.auth.Login(c.Username, c.Password)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

// AuthMiddleware 从 Authorization: Bearer <token> 或 ?token=xxx 取 token，
// 校验通过后把用户信息塞进 context，交给下一个 handler。
func (h *AuthHandler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := ""
		if ah := r.Header.Get("Authorization"); strings.HasPrefix(ah, "Bearer ") {
			tokenStr = strings.TrimPrefix(ah, "Bearer ")
		} else if q := r.URL.Query().Get("token"); q != "" {
			// WebSocket 在浏览器里没法自定义 header，只能用 query 传
			tokenStr = q
		}
		if tokenStr == "" {
			writeErr(w, http.StatusUnauthorized, "缺少 token")
			return
		}
		uid, name, err := h.auth.ParseToken(tokenStr)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		// 用 context 传值，而不是全局变量 —— 请求之间互不干扰
		ctx := withUser(r.Context(), uid, name)
		next(w, r.WithContext(ctx))
	}
}
