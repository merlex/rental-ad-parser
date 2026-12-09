package model

// Ad describes a real estate rental advertisement.
// All fields are exported for use in other packages.
type Ad struct {
	Link    string // Link to the advertisement
	Title   string // Title of the advertisement
	Address string // Address of the property
	Price   int    // Price of the rental
	Square  int    // Square footage of the property
	Floor   int    // Floor number
	Updated string // Date of the last update
}
