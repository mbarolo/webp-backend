package services

import "errors"

var ErrDatabaseDisabled = errors.New("SQLite está deshabilitado temporalmente")
