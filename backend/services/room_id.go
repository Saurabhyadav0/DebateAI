package services

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// roomIDSpace is 10^12, which keeps room IDs numeric while making collisions and
// guessing impractical.
var roomIDSpace = big.NewInt(1_000_000_000_000)

// MaxRoomIDAttempts bounds the retries when a generated room ID is already taken.
const MaxRoomIDAttempts = 5

// GenerateRoomID returns a random 12-digit room ID from a cryptographic source.
func GenerateRoomID() (string, error) {
	n, err := rand.Int(rand.Reader, roomIDSpace)
	if err != nil {
		return "", fmt.Errorf("failed to generate room ID: %w", err)
	}
	return fmt.Sprintf("%012d", n), nil
}
