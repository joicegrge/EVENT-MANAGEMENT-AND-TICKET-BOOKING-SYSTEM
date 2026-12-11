package model

// Venue is the shape every layer uses (and the JSON we return).
type Venue struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	MaxCapacity int    `json:"max_capacity"`
}

// VenueInput is the request body for create (POST) and update (PUT).
type VenueInput struct {
	Name        string `json:"name" binding:"required"`
	Address     string `json:"address" binding:"required"`
	MaxCapacity int    `json:"max_capacity" binding:"gt=0"`
}
