package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/VincentSamuelPaul/notesapi/helpers"
	datatypes "github.com/VincentSamuelPaul/notesapi/types"
)

func (s *APIServer) handleLogin(w http.ResponseWriter, r *http.Request) error {
	if r.Method != "POST" {
		return helpers.WriteJSON(w, http.StatusForbidden, datatypes.ErrorMSG{Error: "not allowed"})
	}
	var user datatypes.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: "internal server error"})
	}
	_user, err := s.store.LoginUser(user)
	if err != nil {
		return helpers.WriteJSON(w, http.StatusForbidden, datatypes.ErrorMSG{Error: err.Error()})
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    _user.Session_token,
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    _user.CSRF_token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false,
	})
	return helpers.WriteJSON(w, http.StatusOK, datatypes.Message{MSG: "login successful"})
}

func (s *APIServer) handleSignUp(w http.ResponseWriter, r *http.Request) error {
	if r.Method != "POST" {
		return helpers.WriteJSON(w, http.StatusForbidden, datatypes.ErrorMSG{Error: "not allowed"})
	}
	var user datatypes.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: "internal server error"})
	}
	_user, err := s.store.SignUpUser(user)
	if err != nil {
		return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    _user.Session_token,
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    _user.CSRF_token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false,
	})

	return helpers.WriteJSON(w, http.StatusAccepted, datatypes.Message{MSG: "new user created"})
}

func (s *APIServer) Authorise(r *http.Request) error {
	csrfToken := r.Header.Get("X-CSRF-Token")
	if csrfToken == "" {
		return errors.New("missing CSRF token")
	}
	sessionCookie, err := r.Cookie("session-token")
	var sessionToken string
	if err == nil {
		sessionToken = sessionCookie.Value
	}
	if err != nil || sessionToken == "" {
		return errors.New("missing or invalid session cookie")
	}
	fmt.Println(csrfToken, sessionToken)
	valid := s.store.FetchSessionToken(sessionToken, csrfToken)
	if !valid {
		return errors.New("unauthorised")
	}

	return nil
}
