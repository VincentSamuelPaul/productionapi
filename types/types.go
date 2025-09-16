package datatypes

import (
	"net/http"
	"time"
)

type APIServer struct {
	listenAddr string
	store      Storage
}

type Storage interface {
	GetData() error
	LoginUser(User) (User, error)
	SignUpUser(User) (User, error)
	FetchSessionToken(string, string) bool
	NewNote(Note) error
	GetNotesByUserID(int) ([]Note, error)
	UpdateNoteByID(Note) error
	DeleteNoteByID(int) error
}

type ApiFunc func(http.ResponseWriter, *http.Request) error

type ErrorMSG struct {
	Error string `json:"error"`
}

type Message struct {
	MSG string `json:"message"`
}

type User struct {
	ID             int       `json:"id"`
	Username       string    `json:"username"`
	Password_hash  string    `json:"password_hash"`
	Email          string    `json:"email"`
	Created_at     time.Time `json:"created_at"`
	Session_token  string    `json:"session_token"`
	CSRF_token     string    `json:"csrf_token"`
	SessionExpires time.Time `json:"session_expires"`
}

type Note struct {
	ID         int       `json:"id"`
	User_ID    int       `json:"user_id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Created_at time.Time `json:"created_at"`
}
