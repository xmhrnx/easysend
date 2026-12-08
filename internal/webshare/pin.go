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

// maxPINTries is how many wrong PINs a link takes before it stops
// accepting any.
const maxPINTries = 10

func cookieName(token string) string {
	if len(token) > 8 {
		token = token[:8]
	}
	return "es_" + token
}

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

// pinLocked reports whether token took too many wrong PINs.
func (s *Server) pinLocked(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fails[token] >= maxPINTries
}

// tryPIN checks a PIN given for token against want, counting wrong ones.
// The limit check and the count share one lock, so guesses sent in
// parallel can't get past the limit.
func (s *Server) tryPIN(token, got, want string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fails[token] >= maxPINTries {
		return ErrPINLocked
	}
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		s.fails[token]++
		return ErrWrongPIN
	}
	return nil
}

func (s *Server) handlePIN(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	var want string
	if sh, ok := s.share(token); ok {
		want = sh.PIN
	} else if s.cfg.DropEnabled() && token == s.cfg.DropToken() {
		want = s.cfg.DropPIN()
	} else {
		s.gone(w)
		return
	}
	// The form is one short field.
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := s.tryPIN(token, r.FormValue("pin"), want); err != nil {
		msg := "That PIN isn't right. Try again."
		if errors.Is(err, ErrPINLocked) {
			msg = err.Error()
		}
		s.renderPIN(w, "pin", msg)
		return
	}
	//nolint:gosec // G124: the pages are plain HTTP on the LAN; Secure would keep the browser from sending the cookie back.
	http.SetCookie(w, &http.Cookie{Name: cookieName(token), Value: pinCookie(token, want), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	// Back to the page, relatively (from .../{token}/pin): http.Redirect
	// would make it absolute, dropping a relay's path.
	w.Header().Set("Location", "../"+url.PathEscape(token))
	w.WriteHeader(http.StatusSeeOther)
}

func clientName(r *http.Request) string {
	ua := r.UserAgent()
	host, _, _ := net.SplitHostPort(r.RemoteAddr) // on error host is "", and the name still reads fine
	return browserName(ua) + " · " + host
}
