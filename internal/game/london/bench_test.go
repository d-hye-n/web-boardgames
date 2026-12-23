package london

import (
	mrand "math/rand"
	"testing"
)

// BenchmarkPlayout is a whole match of easy bots, the unit of the hard bot's
// thinking.
func BenchmarkPlayout(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rng := mrand.New(mrand.NewSource(int64(i)))
		newTable(3, false, rng).playout(0, rng, &bestWeights)
	}
}
