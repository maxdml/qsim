package distribution

// Distribution represents a probability distribution for generating values
type Distribution interface {
	// Next returns the next value from the distribution
	Next() int64
}

