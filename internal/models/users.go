package models

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

// UserModel interface.
type UserModelInterface interface {
	Insert(name, email, password string) error
	Get(id int) (User, error)
	Authenticate(email, password string) (int, error)
	Exists(id int) (bool, error)
}

// User type to hold data for individual user.
type User struct {
	ID       int
	Name     string
	Email    string
	Password []byte
	Created  time.Time
}

type UserModel struct {
	DB *sql.DB
}

// Insert() inserts a new user.
func (m *UserModel) Insert(name, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}

	stmt := `INSERT INTO users (name, email, password, created)
	VALUES(?, ?, ?, UTC_TIMESTAMP())`

	_, err = m.DB.Exec(stmt, name, email, string(hashedPassword))
	if err != nil {
		if mySqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
			if mySqlErr.Number == 1062 && strings.Contains(mySqlErr.Message, "users_uc_email") {
				return ErrDuplicateEmail
			}
			fmt.Print("MySQL errror = " + mySqlErr.Message)
		}
		return err
	}

	return nil
}

// Get() returns a specific user by id.
func (m *UserModel) Get(id int) (User, error) {
	var user User

	stmt := `SELECT id, name, email, password, created FROM users
	WHERE id = ?`

	err := m.DB.QueryRow(stmt, id).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user, ErrNoRecord
		}
		return user, err
	}

	return user, nil
}

// Authenticate() authenticates.
func (m *UserModel) Authenticate(email, password string) (int, error) {
	var id int
	var hashedPassword []byte

	stmt := `SELECT id, password FROM users
	WHERE email = ?`

	err := m.DB.QueryRow(stmt, email).Scan(&id, &hashedPassword)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrInvalidCredentials
		}
		return 0, err
	}

	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return 0, ErrInvalidCredentials
		}
		return 0, err
	}

	return id, nil
}

// Exists() returns if user exists or not.
func (m *UserModel) Exists(id int) (bool, error) {
	var exists bool

	stmt := `SELECT EXISTS(SELECT true FROM users WHERE id = ?)`

	err := m.DB.QueryRow(stmt, id).Scan(&exists)
	return exists, err
}
