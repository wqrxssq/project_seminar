package httpapi

import (
	"context"
	"errors"
)

// errNotImplemented is returned by operations whose domain is not wired yet.
// The product contract does not list 501; this is draft gateway behaviour.
var errNotImplemented = errors.New("not implemented")

func notImplemented[T any]() (T, error) {
	var zero T
	return zero, errNotImplemented
}

// landlord (assembled on the gateway in R8)

func (s *Server) ListLandlordApartments(context.Context, ListLandlordApartmentsRequestObject) (ListLandlordApartmentsResponseObject, error) {
	return notImplemented[ListLandlordApartmentsResponseObject]()
}
