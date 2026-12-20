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

// auth

func (s *Server) RequestSignInCode(context.Context, RequestSignInCodeRequestObject) (RequestSignInCodeResponseObject, error) {
	return notImplemented[RequestSignInCodeResponseObject]()
}

func (s *Server) CreateSession(context.Context, CreateSessionRequestObject) (CreateSessionResponseObject, error) {
	return notImplemented[CreateSessionResponseObject]()
}

func (s *Server) RefreshSession(context.Context, RefreshSessionRequestObject) (RefreshSessionResponseObject, error) {
	return notImplemented[RefreshSessionResponseObject]()
}

func (s *Server) DeleteCurrentSession(context.Context, DeleteCurrentSessionRequestObject) (DeleteCurrentSessionResponseObject, error) {
	return notImplemented[DeleteCurrentSessionResponseObject]()
}

func (s *Server) PutDevice(context.Context, PutDeviceRequestObject) (PutDeviceResponseObject, error) {
	return notImplemented[PutDeviceResponseObject]()
}

// membership (listApartments is tagged passport+membership)

func (s *Server) ListApartments(context.Context, ListApartmentsRequestObject) (ListApartmentsResponseObject, error) {
	return notImplemented[ListApartmentsResponseObject]()
}

func (s *Server) CreateInvite(context.Context, CreateInviteRequestObject) (CreateInviteResponseObject, error) {
	return notImplemented[CreateInviteResponseObject]()
}

func (s *Server) AcceptInvite(context.Context, AcceptInviteRequestObject) (AcceptInviteResponseObject, error) {
	return notImplemented[AcceptInviteResponseObject]()
}

func (s *Server) TransferOwnership(context.Context, TransferOwnershipRequestObject) (TransferOwnershipResponseObject, error) {
	return notImplemented[TransferOwnershipResponseObject]()
}

func (s *Server) RemoveMember(context.Context, RemoveMemberRequestObject) (RemoveMemberResponseObject, error) {
	return notImplemented[RemoveMemberResponseObject]()
}

func (s *Server) CloseTenantSide(context.Context, CloseTenantSideRequestObject) (CloseTenantSideResponseObject, error) {
	return notImplemented[CloseTenantSideResponseObject]()
}

// passport

func (s *Server) CreateApartment(context.Context, CreateApartmentRequestObject) (CreateApartmentResponseObject, error) {
	return notImplemented[CreateApartmentResponseObject]()
}

func (s *Server) GetApartment(context.Context, GetApartmentRequestObject) (GetApartmentResponseObject, error) {
	return notImplemented[GetApartmentResponseObject]()
}

func (s *Server) CreateRoom(context.Context, CreateRoomRequestObject) (CreateRoomResponseObject, error) {
	return notImplemented[CreateRoomResponseObject]()
}

func (s *Server) UpdateRoom(context.Context, UpdateRoomRequestObject) (UpdateRoomResponseObject, error) {
	return notImplemented[UpdateRoomResponseObject]()
}

func (s *Server) CreateAppliance(context.Context, CreateApplianceRequestObject) (CreateApplianceResponseObject, error) {
	return notImplemented[CreateApplianceResponseObject]()
}

func (s *Server) UpdateAppliance(context.Context, UpdateApplianceRequestObject) (UpdateApplianceResponseObject, error) {
	return notImplemented[UpdateApplianceResponseObject]()
}

// metering

func (s *Server) ListMeters(context.Context, ListMetersRequestObject) (ListMetersResponseObject, error) {
	return notImplemented[ListMetersResponseObject]()
}

func (s *Server) CreateMeter(context.Context, CreateMeterRequestObject) (CreateMeterResponseObject, error) {
	return notImplemented[CreateMeterResponseObject]()
}

func (s *Server) ListReadings(context.Context, ListReadingsRequestObject) (ListReadingsResponseObject, error) {
	return notImplemented[ListReadingsResponseObject]()
}

func (s *Server) GetReading(context.Context, GetReadingRequestObject) (GetReadingResponseObject, error) {
	return notImplemented[GetReadingResponseObject]()
}

func (s *Server) PutReading(context.Context, PutReadingRequestObject) (PutReadingResponseObject, error) {
	return notImplemented[PutReadingResponseObject]()
}

// calendar

func (s *Server) ListTasks(context.Context, ListTasksRequestObject) (ListTasksResponseObject, error) {
	return notImplemented[ListTasksResponseObject]()
}

func (s *Server) CreateMaintenanceTask(context.Context, CreateMaintenanceTaskRequestObject) (CreateMaintenanceTaskResponseObject, error) {
	return notImplemented[CreateMaintenanceTaskResponseObject]()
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

// billing

func (s *Server) GetEntitlement(context.Context, GetEntitlementRequestObject) (GetEntitlementResponseObject, error) {
	return notImplemented[GetEntitlementResponseObject]()
}

func (s *Server) SubmitPurchase(context.Context, SubmitPurchaseRequestObject) (SubmitPurchaseResponseObject, error) {
	return notImplemented[SubmitPurchaseResponseObject]()
}

// notification

func (s *Server) GetNotificationPreferences(context.Context, GetNotificationPreferencesRequestObject) (GetNotificationPreferencesResponseObject, error) {
	return notImplemented[GetNotificationPreferencesResponseObject]()
}

func (s *Server) UpdateNotificationPreferences(context.Context, UpdateNotificationPreferencesRequestObject) (UpdateNotificationPreferencesResponseObject, error) {
	return notImplemented[UpdateNotificationPreferencesResponseObject]()
}
