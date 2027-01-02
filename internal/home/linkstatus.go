package home

import (
	"context"
	"time"
)

// LinkReporter is a service that holds the Home Assistant link
// (docs/house-link.md sections 13 and 14) and says how it stands, for
// Admin's status read. Only the copy holding the link knows it.
type LinkReporter interface {
	LinkStatus(ctx context.Context) LinkStatus
}

// LinkStatus is the Home Assistant link as this copy of the wall sees it.
type LinkStatus struct {
	// Linked is true while a link is open and answering.
	Linked bool
	// Since is when the open link began, or when the last one ended; zero
	// when never linked.
	Since time.Time
	// Caller is the open link's address as the wall sees it, in memory only;
	// empty when not linked.
	Caller string
	// Integration and HomeAssistant are the versions from the open link's
	// hello; empty when not linked.
	Integration, HomeAssistant string
	// Refusal is the last refusal's fixed word (already_linked, version,
	// too_big, too_fast, not_protocol, revoked), empty when there was none.
	Refusal string
	// RefusedAt is when Refusal happened.
	RefusedAt time.Time
	// Things is how many things the open link sent.
	Things int
}
