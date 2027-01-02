package portfolio

import "errors"

// ErrUserNotFound indicates that the requested portfolio owner does not exist.
var ErrUserNotFound = errors.New("user not found")

// User identifies a portfolio owner and the investor profile linked to them.
type User struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Profile Profile `json:"profile"`
	// CustomTargets are the user's own targets, used when Profile is
	// ProfileCustom and kept while another profile is active.
	CustomTargets Targets `json:"customTargets,omitempty"`
}
