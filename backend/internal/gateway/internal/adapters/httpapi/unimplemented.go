package httpapi

import "errors"

// errNotImplemented is returned by operations whose domain is not wired yet.
// The product contract does not list 501; this is draft gateway behaviour.
var errNotImplemented = errors.New("not implemented")
