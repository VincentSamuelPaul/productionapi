package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/VincentSamuelPaul/notesapi/helpers"
	datatypes "github.com/VincentSamuelPaul/notesapi/types"
	_ "github.com/lib/pq"
)

type PostgresStore struct {
	DB *sql.DB
}

func NewPostgresStore() (*PostgresStore, error) {
	connStr := "host=db port=5432 user=admin dbname=postgresnotes password=password sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresStore{
		DB: db,
	}, nil
}

func (s *PostgresStore) Init() error {

	query := `CREATE TABLE if not exists users (
			id serial PRIMARY KEY,
			username VARCHAR(50) UNIQUE NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMP,
			session_token TEXT,
			csrf_token TEXT,
			session_expires TIMESTAMP
		);`
	_, err := s.DB.Exec(query)
	if err != nil {
		return err
	}

	query = `CREATE TABLE if not exists notes (
		id serial PRIMARY KEY,
		user_id INT REFERENCES users(id),
		title VARCHAR(50) NOT NULL,
		content TEXT,
		created_at TIMESTAMP
	)`
	_, err = s.DB.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStore) GetData() error {
	return nil
}

func (s *PostgresStore) LoginUser(user datatypes.User) (datatypes.User, error) {
	var _user datatypes.User
	dummy := datatypes.User{ID: -1}

	query := `SELECT id, username, password_hash FROM users WHERE username = $1;`
	err := s.DB.QueryRow(query, user.Username).Scan(&_user.ID, &_user.Username, &_user.Password_hash)
	if err != nil {
		if err == sql.ErrNoRows {
			return dummy, fmt.Errorf("user not found")
		}
		return dummy, err
	}

	if !helpers.CheckPasswordHash(user.Password_hash, _user.Password_hash) {
		return dummy, fmt.Errorf("invalid credentials")
	}

	// Generate tokens
	_user.Session_token = helpers.GenerateToken(32)
	_user.CSRF_token = helpers.GenerateToken(32)

	query = `UPDATE users SET session_token = $1, csrf_token = $2 WHERE username = $3;`
	_, err = s.DB.Exec(query, _user.Session_token, _user.CSRF_token, _user.Username)
	if err != nil {
		return dummy, err
	}

	return _user, nil
}

func (s *PostgresStore) SignUpUser(user datatypes.User) (datatypes.User, error) {
	dummy := datatypes.User{ID: -1}
	hashPassword, err := helpers.HashPassword(user.Password_hash)
	if err != nil {
		return dummy, err
	}
	user.Session_token = helpers.GenerateToken(32)
	user.CSRF_token = helpers.GenerateToken(32)

	user.Created_at = time.Now()
	user.SessionExpires = time.Now().Add(24 * time.Hour)
	query := `insert into users(username, email, password_hash, created_at, session_token, csrf_token, session_expires) values($1, $2, $3, $4, $5, $6, $7);`
	_, err = s.DB.Exec(query, user.Username, user.Email, hashPassword, user.Created_at, user.Session_token, user.CSRF_token, user.SessionExpires)
	fmt.Println(err)
	if err != nil {
		return dummy, err
	}
	return user, nil
}

func (s *PostgresStore) FetchSessionToken(sessionToken, csrfToken string) bool {
	var expiresAt time.Time

	query := `SELECT session_expires FROM users WHERE session_token=$1 AND csrf_token=$2;`
	row := s.DB.QueryRow(query, sessionToken, csrfToken)
	err := row.Scan(&expiresAt)
	if err != nil {
		return false
	}

	if time.Now().After(expiresAt) {
		return false
	}

	return true
}

func (s *PostgresStore) NewNote(note datatypes.Note) error {
	note.Created_at = time.Now()
	query := `insert into notes(user_id, title, content, created_at) values($1, $2, $3, $4);`
	_, err := s.DB.Exec(query, note.User_ID, note.Title, note.Content, note.Created_at)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) GetNotesByUserID(user_id int) ([]datatypes.Note, error) {

	var notes []datatypes.Note

	query := `select * from notes where user_id = $1;`
	data, err := s.DB.Query(query, user_id)
	if err != nil {
		return nil, err
	}
	for data.Next() {
		var note datatypes.Note
		data.Scan(
			&note.ID,
			&note.User_ID,
			&note.Title,
			&note.Content,
			&note.Created_at,
		)
		notes = append(notes, note)
	}

	return notes, nil
}

func (s *PostgresStore) UpdateNoteByID(note datatypes.Note) error {
	query := `UPDATE notes SET title = $1, content = $2 WHERE id = $3;`
	_, err := s.DB.Exec(query, note.Title, note.Content, note.ID)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) DeleteNoteByID(note_id int) error {
	query := `DELETE FROM notes where id = $1;`
	_, err := s.DB.Exec(query, note_id)
	if err != nil {
		return err
	}
	return nil
}
