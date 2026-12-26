package kit

import "context"

type awayWallKey struct{}

// WithAwayWall marks a request that comes from a wall while the household is
// away. Only the server's away gate calls it.
func WithAwayWall(ctx context.Context) context.Context {
	return context.WithValue(ctx, awayWallKey{}, true)
}

// AwayWall reports whether the request comes from a wall while the household
// is away. Such a wall is told only that it is away, the time, and what is
// urgent for everyone, whoever is signed in on it.
func AwayWall(ctx context.Context) bool {
	away, _ := ctx.Value(awayWallKey{}).(bool)
	return away
}
