package domain

import "errors"

var (
	ErrInvalidDay    = errors.New("invalid day")
	ErrInvalidName   = errors.New("name must be 1-80 characters")
	ErrInvalidType   = errors.New("type must be veg or non-veg")
	ErrItemNotFound  = errors.New("menu item not found")
	ErrDuplicateItem = errors.New("item already exists on this day")
)
