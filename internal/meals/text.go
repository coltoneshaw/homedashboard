package meals

import "github.com/coltoneshaw/homedashboard/internal/kit"

// plainText is kit.PlainText, kept only for plan.go, which an open pull
// request is changing; the rest of meals calls the kit directly.
func plainText(s string) string { return kit.PlainText(s) }
