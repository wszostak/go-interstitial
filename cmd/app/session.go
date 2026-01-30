package main

import (
	"net/http"
	"sync"
	"time"
)

type sessionStore struct {
	mu       sync.Mutex
	sessions map[string]*sessionData
}

type sessionData struct {
	createdAt  time.Time
	nonce      string
	difficulty string
}

func newSessionStore() *sessionStore {
	return &sessionStore{
		sessions: make(map[string]*sessionData),
	}
}

func (s *sessionStore) startCleanup(interval time.Duration, maxAge time.Duration) {
	if interval <= 0 || maxAge <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			s.cleanupExpired(maxAge)
		}
	}()
}

func (s *sessionStore) cleanupExpired(maxAge time.Duration) {
	cutoff := time.Now().Add(-maxAge)

	s.mu.Lock()
	defer s.mu.Unlock()

	for id, session := range s.sessions {
		if session.createdAt.Before(cutoff) {
			delete(s.sessions, id)
		}
	}
}

func (s *sessionStore) getOrCreateID(cookieName string, w http.ResponseWriter, r *http.Request) (string, error) {
	if cookie, err := r.Cookie(cookieName); err == nil && cookie.Value != "" {
		s.mu.Lock()
		if _, ok := s.sessions[cookie.Value]; ok {
			s.mu.Unlock()
			return cookie.Value, nil
		}
		s.mu.Unlock()
	}

	sid, err := NewUUID()
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	s.sessions[sid] = &sessionData{createdAt: time.Now()}
	s.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})

	return sid, nil
}

func (s *sessionStore) setNonce(sid string, nonce string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, ok := s.sessions[sid]; ok {
		session.nonce = nonce
	}
}

func (s *sessionStore) setDifficulty(sid string, difficulty string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, ok := s.sessions[sid]; ok {
		session.difficulty = difficulty
	}
}

func (s *sessionStore) getNonce(sid string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, ok := s.sessions[sid]; ok {
		return session.nonce
	}

	return ""
}

func (s *sessionStore) getDifficulty(sid string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, ok := s.sessions[sid]; ok {
		return session.difficulty
	}

	return ""
}
