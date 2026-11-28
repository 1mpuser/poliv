package api

import (
	"errors"
	"net/http"

	"poliv/internal/models"
	"poliv/internal/telegram"
)

func telegramError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, telegram.ErrStorage) {
		status = http.StatusInternalServerError
	}
	writeDetail(w, status, err.Error())
}

func (s *Server) telegramSettings(w http.ResponseWriter, r *http.Request, user *models.User) {
	out, err := s.Telegram.Settings(r.Context(), user.ID)
	writeTelegramSettings(w, out, err)
}

func (s *Server) configureTelegram(w http.ResponseWriter, r *http.Request, user *models.User) {
	var body struct {
		Token string `json:"token"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := decodeJSON(r, &body); err != nil {
		writeValidation(w, nil)
		return
	}
	out, err := s.Telegram.Configure(r.Context(), user.ID, body.Token)
	writeTelegramSettings(w, out, err)
}

func (s *Server) connectTelegram(w http.ResponseWriter, r *http.Request, user *models.User) {
	out, err := s.Telegram.Connect(r.Context(), user.ID)
	writeTelegramSettings(w, out, err)
}

func (s *Server) updateTelegram(w http.ResponseWriter, r *http.Request, user *models.User) {
	var body struct {
		IncludeFeeding *bool `json:"include_feeding"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := decodeJSON(r, &body); err != nil || body.IncludeFeeding == nil {
		writeValidation(w, nil)
		return
	}
	writeTelegramAction(w, s.Telegram.SetFeeding(r.Context(), user.ID, *body.IncludeFeeding))
}

func (s *Server) disconnectTelegram(w http.ResponseWriter, r *http.Request, user *models.User) {
	writeTelegramAction(w, s.Telegram.Disconnect(r.Context(), user.ID))
}

func (s *Server) testTelegram(w http.ResponseWriter, r *http.Request, user *models.User) {
	writeTelegramAction(w, s.Telegram.Test(r.Context(), user.ID))
}

func writeTelegramSettings(w http.ResponseWriter, out telegram.Settings, err error) {
	if err != nil {
		telegramError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func writeTelegramAction(w http.ResponseWriter, err error) {
	if err != nil {
		telegramError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
