package distribution

import (
	"math/rand"
	"time"
)

// Uniform represents a uniform distribution over [min, max]
type Uniform struct {
	rng *rand.Rand
	min int64
	max int64
}

// NewUniform creates a new uniform distribution
func NewUniform(min, max int64) *Uniform {
	return &Uniform{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
		min: min,
		max: max,
	}
}

// Next returns a random value from the uniform distribution [min, max]
func (u *Uniform) Next() int64 {
	if u.min == u.max {
		return u.min
	}
	return u.min + int64(u.rng.Intn(int(u.max-u.min+1)))
}

