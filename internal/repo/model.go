package repo

import "errors"

var ErrNotFound = errors.New("not found")

var ErrLoginTaken = errors.New("login is taken")
