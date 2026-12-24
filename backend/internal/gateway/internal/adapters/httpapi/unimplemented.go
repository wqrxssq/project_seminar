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

// passport replacement and calendar completion stay 501 until those facts are wired.

func (s *Server) ReplaceAppliance(context.Context, ReplaceApplianceRequestObject) (ReplaceApplianceResponseObject, error) {
	return notImplemented[ReplaceApplianceResponseObject]()
}

func (s *Server) CompleteMaintenanceTask(context.Context, CompleteMaintenanceTaskRequestObject) (CompleteMaintenanceTaskResponseObject, error) {
	return notImplemented[CompleteMaintenanceTaskResponseObject]()
}

// payments

func (s *Server) GetPayment(context.Context, GetPaymentRequestObject) (GetPaymentResponseObject, error) {
	return notImplemented[GetPaymentResponseObject]()
}

func (s *Server) AttachPaymentReceipt(context.Context, AttachPaymentReceiptRequestObject) (AttachPaymentReceiptResponseObject, error) {
	return notImplemented[AttachPaymentReceiptResponseObject]()
}

func (s *Server) SubmitPayment(context.Context, SubmitPaymentRequestObject) (SubmitPaymentResponseObject, error) {
	return notImplemented[SubmitPaymentResponseObject]()
}

func (s *Server) ConfirmPayment(context.Context, ConfirmPaymentRequestObject) (ConfirmPaymentResponseObject, error) {
	return notImplemented[ConfirmPaymentResponseObject]()
}

// documents

func (s *Server) ListDocuments(context.Context, ListDocumentsRequestObject) (ListDocumentsResponseObject, error) {
	return notImplemented[ListDocumentsResponseObject]()
}

func (s *Server) CreateDocument(context.Context, CreateDocumentRequestObject) (CreateDocumentResponseObject, error) {
	return notImplemented[CreateDocumentResponseObject]()
}

func (s *Server) DeleteDocument(context.Context, DeleteDocumentRequestObject) (DeleteDocumentResponseObject, error) {
	return notImplemented[DeleteDocumentResponseObject]()
}

// landlord (assembled on the gateway in R8)

func (s *Server) ListLandlordApartments(context.Context, ListLandlordApartmentsRequestObject) (ListLandlordApartmentsResponseObject, error) {
	return notImplemented[ListLandlordApartmentsResponseObject]()
}

// history

func (s *Server) ListHistory(context.Context, ListHistoryRequestObject) (ListHistoryResponseObject, error) {
	return notImplemented[ListHistoryResponseObject]()
}
