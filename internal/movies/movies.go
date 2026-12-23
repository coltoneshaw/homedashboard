// Package movies is what to watch on family night. It reads Seerr, the
// family's own request manager (https://github.com/seerr-team/seerr), for
// what is coming out, what is already at home and what has been asked for.
//
// This is the start of it: the Seerr connection and nothing built on it yet.
// The tables, the routes and the sync come in later changes.
package movies

import "github.com/coltoneshaw/homedashboard/internal/home"

// ID is the module's key and its topic.
const ID = "movies"

// Service is the movies module.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }
