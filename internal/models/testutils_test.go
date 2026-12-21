package models

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
)

// getEnv() returns environment variable if exist otherwise fallback string.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func newTestDB(t *testing.T) *sql.DB {
	dbURL_test := fmt.Sprintf("%s:%s@%s(%s)/%s?%s",
		getEnv("DB_USER_TEST", "web_test"),
		getEnv("DB_PASS_TEST", "pa$$word"),
		getEnv("DB_PROT", "tcp"),
		getEnv("DB_ADDR", ""),
		getEnv("DB_NAME_TEST", "mydb"),
		"parseTime=true&multiStatements=true",
	)

	db, err := sql.Open("mysql", dbURL_test)
	if err != nil {
		t.Fatal(err)
	}

	script, err := os.ReadFile("./testdata/setup.sql")
	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	_, err = db.Exec(string(script))
	if err != nil {
		db.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		defer db.Close()

		script, err := os.ReadFile("./testdata/teardown.sql")
		if err != nil {
			t.Fatal(err)
		}

		_, err = db.Exec(string(script))
		if err != nil {
			t.Fatal(err)
		}
	})

	return db
}
