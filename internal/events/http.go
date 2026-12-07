package events

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"time"
)

const (
	hookPath     = "/api/v1/webhooks/gitea/{instance}"
	maxEventBody = 1 << 20
)

var deliveryPattern = regexp.MustCompile(`^[A-Fa-f0-9]{8}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{12}$`)

type push struct {
	Ref        string `json:"ref"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Repository struct {
		ID int64 `json:"id"`
	} `json:"repository"`
}

func (s *Service) Register(mux *http.ServeMux) {
	if s != nil {
		mux.HandleFunc("POST "+hookPath, s.receive)
	}
}

func (s *Service) receive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	target := s.store.source
	if r.PathValue("instance") != target.instance {
		http.NotFound(w, r)
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		http.Error(w, "expected a JSON Gitea delivery", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxEventBody)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var size *http.MaxBytesError
		if errors.As(err, &size) {
			http.Error(w, "Gitea delivery exceeds the body limit", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "could not read Gitea delivery", http.StatusBadRequest)
		}
		return
	}
	if !s.validSignature(r, body) {
		http.Error(w, "Gitea delivery signature rejected", http.StatusUnauthorized)
		return
	}
	delivery := r.Header.Values("X-Gitea-Delivery")
	event := r.Header.Values("X-Gitea-Event")
	if len(delivery) != 1 || !deliveryPattern.MatchString(delivery[0]) || len(event) != 1 || event[0] == "" {
		http.Error(w, "invalid Gitea delivery headers", http.StatusBadRequest)
		return
	}
	if event[0] != "push" {
		http.Error(w, "unsupported Gitea event", http.StatusUnprocessableEntity)
		return
	}
	var payload push
	if err := json.Unmarshal(body, &payload); err != nil || payload.Repository.ID < 1 ||
		payload.Ref == "" || !commitPattern.MatchString(payload.Before) || !commitPattern.MatchString(payload.After) {
		http.Error(w, "invalid Gitea push payload", http.StatusBadRequest)
		return
	}
	if payload.Repository.ID != target.repoID {
		http.Error(w, "Gitea delivery is outside the registered repository", http.StatusForbidden)
		return
	}
	if payload.Ref != "refs/heads/"+target.branch {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	digest := sha256.Sum256(body)
	duplicate, err := s.store.accept(ctx, delivery[0], digest[:])
	switch {
	case errors.Is(err, errDeliveryConflict):
		http.Error(w, "conflicting Gitea delivery identifier", http.StatusConflict)
	case err != nil:
		http.Error(w, "Gitea delivery could not be persisted", http.StatusServiceUnavailable)
	default:
		status := "accepted"
		if duplicate {
			status = "duplicate"
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(struct {
			Status string `json:"status"`
		}{status})
	}
}

func (s *Service) validSignature(r *http.Request, body []byte) bool {
	headers := r.Header.Values("X-Gitea-Signature")
	if len(headers) != 1 || len(headers[0]) != sha256.Size*2 {
		return false
	}
	signature, err := hex.DecodeString(headers[0])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, s.signingKey)
	_, _ = mac.Write(body)
	return hmac.Equal(signature, mac.Sum(nil))
}
