package models

import (
	"strings"
	"testing"

	"letsgo.rumi/internal/assert"
)

func TestUserModel_Insert(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	tests := []struct {
		name         string
		userName     string
		userEmail    string
		userPassword string
		wantErr      bool
	}{
		{
			name:         "Valid data",
			userName:     "foo",
			userEmail:    "bar@example.com",
			userPassword: "pa$$word",
			wantErr:      false,
		},
		{
			name:         "Duplicate email",
			userName:     "foo",
			userEmail:    "alice@example.com",
			userPassword: "pa$$word",
			wantErr:      true,
		},
		{
			name:         "Long password",
			userName:     "foo",
			userEmail:    "alice@example.com",
			userPassword: strings.Repeat("pa$$word", 20),
			wantErr:      true,
		},
		{
			name:         "Empty",
			userName:     "",
			userEmail:    "",
			userPassword: "",
			wantErr:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			m := UserModel{db}

			err := m.Insert(tt.userName, tt.userEmail, tt.userPassword)

			assert.WantErr(t, err, tt.wantErr)
		})
	}
}

func TestUserModel_Get(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	tests := []struct {
		name    string
		id      int
		want    int
		wantErr bool
	}{
		{
			name:    "Valid ID",
			id:      1,
			want:    1,
			wantErr: false,
		},
		{
			name:    "Zero ID",
			id:      0,
			want:    0,
			wantErr: true,
		},
		{
			name:    "Negative ID",
			id:      -1,
			want:    0,
			wantErr: true,
		},
		{
			name:    "Non-existent ID",
			id:      2,
			want:    0,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			m := UserModel{db}

			user, err := m.Get(tt.id)

			assert.Equal(t, user.ID, tt.want)
			assert.WantErr(t, err, tt.wantErr)
		})
	}
}

func TestUserModel_Exists(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	tests := []struct {
		name string
		id   int
		want bool
	}{
		{
			name: "Valid ID",
			id:   1,
			want: true,
		},
		{
			name: "Zero ID",
			id:   0,
			want: false,
		},
		{
			name: "Negative ID",
			id:   -1,
			want: false,
		},
		{
			name: "Non-existent ID",
			id:   2,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			m := UserModel{db}

			exists, err := m.Exists(tt.id)

			assert.Equal(t, exists, tt.want)
			assert.NilError(t, err)
		})
	}
}

func TestUserModel_Authenticate(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	const (
		validId       = 2
		validName     = "foo"
		validEmail    = "bar@email.com"
		validPassword = "pa$$word"
	)

	tests := []struct {
		name     string
		email    string
		password string
		want     int
		wantErr  bool
	}{
		{
			name:     "Valid data",
			email:    validEmail,
			password: validPassword,
			want:     validId,
			wantErr:  false,
		},
		{
			name:     "Invalid email",
			email:    "foo@example.com",
			password: validPassword,
			want:     0,
			wantErr:  true,
		},
		{
			name:     "Invalid password",
			email:    validEmail,
			password: "somepass",
			want:     0,
			wantErr:  true,
		},
		{
			name:     "Long password",
			email:    validEmail,
			password: strings.Repeat("pa$$word", 20),
			want:     0,
			wantErr:  true,
		},
		{
			name:     "Empty",
			email:    "",
			password: "",
			want:     0,
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			m := UserModel{db}

			err := m.Insert(validName, validEmail, validPassword)
			assert.NilError(t, err)

			userId, err := m.Authenticate(tt.email, tt.password)

			assert.Equal(t, userId, tt.want)
			assert.WantErr(t, err, tt.wantErr)
		})
	}
}
