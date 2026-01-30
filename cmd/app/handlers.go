package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type appHandlers struct {
	cfg      config
	sessions *sessionStore
}

func newAppHandlers(cfg config, sessions *sessionStore) *appHandlers {
	return &appHandlers{
		cfg:      cfg,
		sessions: sessions,
	}
}

func (h *appHandlers) register(mux *http.ServeMux) {
	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/challenge", h.handleChallenge)
}

func (h *appHandlers) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	passedCookie, err := r.Cookie("passed_challenge")
	if err != nil {
		http.Redirect(w, r, "/challenge", http.StatusFound)
		return
	}

	valid := isPassedChallengeValueValid(r.RemoteAddr, h.cfg.Secret, passedCookie.Value)

	indexTemplatePath := filepath.Join("resources", "index.html")
	indexTemplate, err := template.ParseFiles(indexTemplatePath)
	if err != nil {
		log.Printf("template parse error: %v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := indexTemplate.Execute(w, map[string]any{
		"CookieValue": passedCookie.Value,
		"Valid":       valid,
	}); err != nil {
		log.Printf("template execute error: %v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
}

func (h *appHandlers) handleChallenge(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sid, err := h.sessions.getOrCreateID(h.cfg.SessionCookieName, w, r)
		if err != nil {
			log.Printf("session error: %v", err)
			http.Error(w, "session error", http.StatusInternalServerError)
			return
		}

		nonce, err := NewUUID()
		if err != nil {
			log.Printf("nonce generation error: %v", err)
			http.Error(w, "nonce error", http.StatusInternalServerError)
			return
		}
		difficulty := h.cfg.Difficulty

		h.sessions.setNonce(sid, nonce)
		h.sessions.setDifficulty(sid, difficulty)

		challengeTemplatePath := filepath.Join("resources", "challenge.html")
		challengeTemplate, err := template.ParseFiles(challengeTemplatePath)
		if err != nil {
			log.Printf("template parse error: %v", err)
			http.Error(w, "template error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := challengeTemplate.Execute(w, map[string]string{
			"Nonce":      nonce,
			"Difficulty": difficulty,
		}); err != nil {
			log.Printf("template execute error: %v", err)
			http.Error(w, "template error", http.StatusInternalServerError)
			return
		}
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		sid, err := h.sessions.getOrCreateID(h.cfg.SessionCookieName, w, r)
		if err != nil {
			log.Printf("session error: %v", err)
			http.Error(w, "session error", http.StatusInternalServerError)
			return
		}

		nonce := r.FormValue("nonce")
		solution := r.FormValue("solution")
		interaction := r.FormValue("interaction")

		if nonce == "" || solution == "" {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}

		sessionNonce := h.sessions.getNonce(sid)
		if sessionNonce == "" || sessionNonce != nonce {
			http.Error(w, "invalid nonce", http.StatusBadRequest)
			return
		}

		difficulty := h.sessions.getDifficulty(sid)
		if difficulty == "" {
			http.Error(w, "missing difficulty", http.StatusBadRequest)
			return
		}

		hashBytes := sha256.Sum256([]byte(nonce + solution))
		hash := hex.EncodeToString(hashBytes[:])
		if !strings.HasPrefix(hash, difficulty) || interaction != "1" {
			http.Error(w, "invalid solution", http.StatusBadRequest)
			return
		}

		log.Printf("challenge solved: sid=%s nonce=%s solution=%s interaction=%s hash=%s", sid, nonce, solution, interaction, hash)

		cookieValue := generatePassedChallengeValue(r.RemoteAddr, time.Now().Format("20060102"), h.cfg.Secret)

		log.Printf("set cookie: sid=%s value=%s", sid, cookieValue)

		passedCookie := &http.Cookie{
			Name:     "passed_challenge",
			Value:    cookieValue,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Expires:  time.Now().Add(24 * time.Hour),
		}
		http.SetCookie(w, passedCookie)
		http.Redirect(w, r, "/", http.StatusFound)
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
}

func isPassedChallengeValueValid(remoteAddr string, secret string, value string) bool {
	parts := strings.Split(value, "|")
	if len(parts) != 2 {
		return false
	}
	expectedValue := generatePassedChallengeValue(remoteAddr, parts[0], secret)
	return expectedValue == value
}

func generatePassedChallengeValue(remoteAddr string, clear string, secret string) string {
	ip := remoteAddrIP(remoteAddr)
	hashBytes := sha256.Sum256([]byte(ip + clear + secret))
	return fmt.Sprintf("%s|%s", clear, hex.EncodeToString(hashBytes[:]))
}

func remoteAddrIP(remoteAddr string) string {
	if idx := strings.LastIndex(remoteAddr, ":"); idx != -1 {
		return remoteAddr[:idx]
	}

	return remoteAddr
}
