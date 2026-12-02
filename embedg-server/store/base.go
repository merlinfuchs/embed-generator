package store

import "errors"

var ErrNotFound = errors.New("not found")
var ErrAlreadyExists = errors.New("already exists")

// ErrUnavailable is a store that can't be reached right now, like object storage answering 503.
// The same request can work when it's tried again later.
var ErrUnavailable = errors.New("unavailable")
