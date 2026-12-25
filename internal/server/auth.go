package server

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	sessionLifetime  = 12 * time.Hour
	maxSessions      = 128
	maxFailuresPerIP = 10
	maxFailureIPs    = 4096
)

var errInvalidKey = errors.New("密钥不正确，请检查服务启动时显示的密钥")

// NewAccessKey creates the printable key used when no key was configured.
func NewAccessKey() string {
	return secret(16)
}

func secret(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

type auth struct {
	token    [32]byte
	mu       sync.Mutex
	sessions map[string]time.Time
	failures map[string]int
	reset    time.Time
}

func newAuth(key string) *auth {
	return &auth{
		token:    sha256.Sum256([]byte(key)),
		sessions: make(map[string]time.Time),
	}
}

func (a *auth) login(w http.ResponseWriter, r *http.Request, token string) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	id, err := a.createSession(ip, token)
	switch {
	case err == nil:
		reply(w, http.StatusOK, map[string]string{"session": id})
	case errors.Is(err, errInvalidKey):
		fail(w, http.StatusUnauthorized, err.Error())
	default:
		fail(w, http.StatusTooManyRequests, err.Error())
	}
}

func (a *auth) createSession(ip, token string) (string, error) {
	hash := sha256.Sum256([]byte(token))
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	if !now.Before(a.reset) {
		a.failures = make(map[string]int)
		a.reset = now.Add(time.Minute)
	}
	if a.failures[ip] >= maxFailuresPerIP || len(a.failures) >= maxFailureIPs {
		return "", errors.New("尝试次数过多，请稍后再试")
	}
	if subtle.ConstantTimeCompare(a.token[:], hash[:]) != 1 {
		a.failures[ip]++
		return "", errInvalidKey
	}

	delete(a.failures, ip)
	for key, expires := range a.sessions {
		if !now.Before(expires) {
			delete(a.sessions, key)
		}
	}
	if len(a.sessions) >= maxSessions {
		return "", errors.New("会话数已达上限，请退出闲置的会话")
	}
	id := secret(32)
	a.sessions[id] = now.Add(sessionLifetime)
	return id, nil
}

func (a *auth) authorize(header string, logout bool) bool {
	id, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	valid := time.Now().Before(a.sessions[id])
	if !valid || logout {
		delete(a.sessions, id)
	}
	return valid
}
