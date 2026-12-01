package webshare

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
)

func cookieName(token string) string { return "es_" + token[:8] }

func pinCookie(token, pin string) string {
	sum := sha256.Sum256([]byte(token + "\x00" + pin))
	return hex.EncodeToString(sum[:])
}

// unlocked reports whether the request may use token (PIN given or none
// needed).
func unlocked(r *http.Request, token, pin string) bool {
	if pin == "" {
		return true
	}
	c, err := r.Cookie(cookieName(token))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(pinCookie(token, pin))) == 1
}

var errLocked = errors.New("too many wrong PINs")

func (s *Server) handlePIN(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	var want string
	if sh, ok := s.share(token); ok {
		want = sh.PIN
	} else if token == s.cfg.DropToken() {
		want = s.cfg.DropPIN()
	} else {
		s.gone(w)
		return
	}
	s.mu.Lock()
	locked := s.fails[token] >= 10
	s.mu.Unlock()
	if locked {
		s.renderPIN(w, "pin", errLocked.Error())
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.FormValue("pin")), []byte(want)) != 1 {
		s.mu.Lock()
		s.fails[token]++
		s.mu.Unlock()
		s.renderPIN(w, "pin", "That PIN isn't right. Try again.")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName(token), Value: pinCookie(token, want), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	// Back to the page, relatively (from .../{token}/pin): http.Redirect
	// would make it absolute, dropping a relay's path.
	w.Header().Set("Location", "../"+url.PathEscape(token))
	w.WriteHeader(http.StatusSeeOther)
}

func clientName(r *http.Request) string {
	ua := r.UserAgent()
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return browserName(ua) + " · " + host
}
