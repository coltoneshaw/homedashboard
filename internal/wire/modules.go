package wire

// Module is one part of the dashboard and whether this family has it on.
type Module struct {
	// ID is the module's key: "meals".
	ID   string `json:"id"`
	Name string `json:"name"`
	// About is one line on what the module is.
	About string `json:"about"`
	// IsEnabled is false for a module a parent switched off: it leaves the
	// dock, its pages do not open and its tiles are not drawn.
	IsEnabled bool `json:"isEnabled"`
	// IsCore marks a module that cannot be switched off.
	IsCore bool `json:"isCore"`
}

// ModuleList is the response of GET /api/v1/modules, in dock order.
type ModuleList struct {
	Modules []Module `json:"modules"`
}

// ModuleInput is the request body for PUT /api/v1/modules/{id}.
type ModuleInput struct {
	IsEnabled bool `json:"isEnabled"`
}
