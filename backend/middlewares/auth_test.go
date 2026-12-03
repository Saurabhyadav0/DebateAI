package middlewares

import (
	"bytes"
	"log"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestValidateJWTDoesNotLogClaims(t *testing.T) {
	const secret = "test-secret"
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user@example.com",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	if _, err := validateJWT(token, secret); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 0 {
		t.Errorf("successful validation wrote to the log: %s", logs.String())
	}
}
