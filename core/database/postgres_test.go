package database

import (
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestOptions_DSN_EscapesPassword(t *testing.T) {

	opts := Options{
		Host:     "localhost",
		Port:     "5432",
		Name:     "test",
		User:     "test",
		Password: "p@ss/word",
		SSLMode:  "disable",
	}

	dsn := opts.DSN()

	u, err := url.Parse(dsn)

	if err != nil {
		t.Fatalf("Parse url error : %v", err)
	}

	if u.Host != "localhost:5432" {
		t.Errorf("Host got = %s, want = %s", u.Host, "localhost:5432")
	}

	if u.Path != "/test" {
		t.Errorf("Path got = %s, want = %s", u.Path, "/test")
	}

	pwd, ok := u.User.Password()

	if !ok || pwd != "p@ss/word" {
		t.Errorf("Password got = %s, want = %s", pwd, "p@ss/word")
	}

	if u.Query().Get("sslmode") != "disable" {
		t.Errorf("Sslmode got = %s, want = %s", u.Query().Get("sslmode"), "disable")
	}

}

func TestConnect_Unreachable(t *testing.T) {
	opts := Options{
		Host:           "127.0.0.1",
		Port:           "1",
		ConnectTimeout: 2 * time.Second,
		MaxConns:       1,
	}

	ctx := t.Context()

	pool, err := Connect(ctx, opts)

	if err == nil {
		t.Fatal("Connect() error = nil, want error")
	}

	if pool != nil {
		t.Errorf("Pool want to nil")
	}
}

func TestConnect_Ok(t *testing.T) {
	password := os.Getenv("DB_PASSWORD")
	username := os.Getenv("DB_USERNAME")
	db := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	if password == "" {
		t.Skip("DB_PASSWORD Not set, skipping integration test")
	}

	if port == "" {
		port = "5432"
	}

	opts := Options{
		Host:           "localhost",
		Port:           port,
		Name:           db,
		User:           username,
		Password:       password,
		SSLMode:        "disable",
		MaxConns:       1,
		ConnectTimeout: 2 * time.Second,
	}
	ctx := t.Context()

	pool, err := Connect(ctx, opts)

	if err != nil {
		t.Fatalf("Connect() got an error :%v", err)
	}

	defer pool.Close()
}

func TestConnect_InvalidMaxConns(t *testing.T) {

	opts := Options{
		Host:           "localhost",
		SSLMode:        "disable",
		MaxConns:       0,
		ConnectTimeout: 2 * time.Second,
	}

	ctx := t.Context()
	_, err := Connect(ctx, opts)

	if err == nil {
		t.Fatalf("Connect() got nil, want error")
	}

	if !strings.Contains(err.Error(), "MaxConns") {
		t.Errorf("Expected error message to contain 'invalid MaxConns', got: %v", err)
	}
}

func TestConnect_DefaultTimeout(t *testing.T) {
	password := os.Getenv("DB_PASSWORD")
	username := os.Getenv("DB_USERNAME")
	db := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	if password == "" {
		t.Skip("DB_PASSWORD Not set, skipping integration test")
	}

	if port == "" {
		port = "5432"
	}

	opts := Options{
		Host:     "localhost",
		Port:     port,
		Name:     db,
		User:     username,
		Password: password,
		SSLMode:  "disable",
		MaxConns: 1,
	}

	ctx := t.Context()

	pool, err := Connect(ctx, opts)

	if err != nil {
		t.Fatalf("Connect() got error = %v, want nil", err)
	}

	defer pool.Close()

}
