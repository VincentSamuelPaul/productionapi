package api

import (
	"log"
	"net/http"

	"github.com/VincentSamuelPaul/notesapi/helpers"
	datatypes "github.com/VincentSamuelPaul/notesapi/types"
	"github.com/gorilla/mux"
)

type APIServer struct {
	listenAddr string
	store      datatypes.Storage
}

func NewAPIServer(listenAddr string, store datatypes.Storage) *APIServer {
	return &APIServer{
		listenAddr: listenAddr,
		store:      store,
	}
}

func (server *APIServer) Run() {
	router := mux.NewRouter()

	router.HandleFunc("/test", makeHTTPHandleFunc(server.handleTest))
	// AUTH
	router.HandleFunc("/auth/login", makeHTTPHandleFunc(server.handleLogin))
	router.HandleFunc("/auth/signup", makeHTTPHandleFunc(server.handleSignUp))
	// NOTES
	router.HandleFunc("/notes", makeHTTPHandleFunc(server.handleNotes))

	log.Printf("\n\nNotes API running on: %s\n", server.listenAddr)

	http.ListenAndServe(server.listenAddr, router)
}

func makeHTTPHandleFunc(f datatypes.ApiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			helpers.WriteJSON(w, http.StatusBadRequest, datatypes.ErrorMSG{Error: err.Error()})
		}
	}
}
