package main

// IDs come from kernel devices. Never use a UI-supplied path or bus for writes.
type display struct {
	ID                        string `json:"id"`
	Name                      string `json:"name"`
	dir, connector, bus, hint string
}
type screens struct {
	main, pad display
	choices   []display
}
