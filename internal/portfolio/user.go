package portfolio

import "errors"

// ErrUserNotFound indicates that the requested portfolio owner does not exist.
var ErrUserNotFound = errors.New("user not found")

// User identifies a portfolio owner.
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
