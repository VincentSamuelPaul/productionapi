package api

import (
	"encoding/json"
	"net/http"

	"strconv"

	"github.com/VincentSamuelPaul/notesapi/helpers"
	datatypes "github.com/VincentSamuelPaul/notesapi/types"
)

func (s *APIServer) handleTest(w http.ResponseWriter, r *http.Request) error {
	return helpers.WriteJSON(w, http.StatusOK, "testing")
}

func (s *APIServer) handleNotes(w http.ResponseWriter, r *http.Request) error {

	if r.Method == "POST" {
		if err := s.Authorise(r); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		var note datatypes.Note
		if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.Message{MSG: "wrong note data format"})
		}
		err := s.store.NewNote(note)
		if err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		return helpers.WriteJSON(w, http.StatusAccepted, datatypes.Message{MSG: "new note created"})
	}

	if r.Method == "GET" {
		if err := s.Authorise(r); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		idStr := r.FormValue("user_id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return helpers.WriteJSON(w, http.StatusBadRequest, datatypes.ErrorMSG{Error: "invalid user_id"})
		}
		notes, err := s.store.GetNotesByUserID(id)
		if err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		return helpers.WriteJSON(w, http.StatusOK, notes)
	}

	if r.Method == "PUT" {
		if err := s.Authorise(r); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		var note datatypes.Note
		if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.Message{MSG: "wrong note data format"})
		}
		err := s.store.UpdateNoteByID(note)
		if err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		return helpers.WriteJSON(w, http.StatusAccepted, datatypes.Message{MSG: "note edited"})
	}

	if r.Method == "DELETE" {
		if err := s.Authorise(r); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		var id struct {
			Note_id int `json:"note_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&id); err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.Message{MSG: "wrong note data format"})
		}
		err := s.store.DeleteNoteByID(id.Note_id)
		if err != nil {
			return helpers.WriteJSON(w, http.StatusInternalServerError, datatypes.ErrorMSG{Error: err.Error()})
		}
		return helpers.WriteJSON(w, http.StatusAccepted, datatypes.Message{MSG: "note deleted"})
	}

	return helpers.WriteJSON(w, http.StatusMethodNotAllowed, datatypes.ErrorMSG{Error: "method not allowed"})
}
