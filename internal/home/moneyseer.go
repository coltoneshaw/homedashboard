package home

import "context"

// MoneySeer answers which budget categories are there for the reader:
// Money. Another module that keeps a link to a category asks it before it
// lists or sets the link, so it never reads Money's tables. One module
// offers it.
type MoneySeer interface {
	// SeenCategories is the budget app's ids in refs that name a category
	// in the latest kept month (the one before until a new month is first
	// read) that the budget does not hide and that the reader in ctx
	// may see, in the order asked, each once. One that is gone, hidden or
	// never was is left out, and the answer cannot tell them apart.
	SeenCategories(ctx context.Context, refs []string) ([]string, error)
}
