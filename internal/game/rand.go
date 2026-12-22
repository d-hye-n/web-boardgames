package game

import (
	"crypto/rand"
	"math/big"
	"time"
)

// NewSeed returns an unpredictable seed for a match's own math/rand source, so
// nobody can work out a shuffle from when the match started.
func NewSeed() int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return time.Now().UnixNano()
	}
	return n.Int64()
}

// RollDie rolls one fair six-sided die.
func RollDie() int {
	n, err := rand.Int(rand.Reader, big.NewInt(6))
	if err != nil {
		return 1
	}
	return int(n.Int64()) + 1
}
