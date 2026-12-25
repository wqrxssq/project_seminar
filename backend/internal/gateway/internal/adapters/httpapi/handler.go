package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/billinggrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/calendargrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/contentgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/documentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/historygrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/identitygrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/mediagrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/membershipgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/meteringgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/notificationgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/passportgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/gateway/internal/adapters/paymentsgrpc"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

// Stories is the content backend the HTTP adapter needs.
type Stories interface {
	ListStories(ctx context.Context) ([]contentgrpc.Story, error)
	GetStory(ctx context.Context, id string) (contentgrpc.Story, error)
}

// Identity is the login backend the HTTP adapter needs.
type Identity interface {
	RequestSignInCode(ctx context.Context, phone string) error
	CreateSession(ctx context.Context, phone, code string) (identitygrpc.Session, error)
	RefreshSession(ctx context.Context, refreshToken string) (identitygrpc.Session, error)
	RevokeSession(ctx context.Context, userID, sessionID string) error
	PutDevice(ctx context.Context, userID, platform, pushToken, timezone string) error
}

// Passport is the apartment backend the HTTP adapter needs.
type Passport interface {
	CreateApartment(ctx context.Context, userID, role string) (passportgrpc.Apartment, error)
	ListApartments(ctx context.Context, userID string) ([]passportgrpc.Apartment, error)
	GetApartment(ctx context.Context, userID, apartmentID string) (passportgrpc.Apartment, error)
	CreateRoom(ctx context.Context, userID, apartmentID, name string) (passportgrpc.Room, error)
	UpdateRoom(ctx context.Context, userID, apartmentID, roomID, name string) (passportgrpc.Room, error)
	CreateAppliance(ctx context.Context, userID, apartmentID, name, roomID string) (passportgrpc.Appliance, error)
	UpdateAppliance(ctx context.Context, userID, apartmentID, applianceID, name, roomID string) (passportgrpc.Appliance, error)
	ReplaceAppliance(ctx context.Context, userID, apartmentID, applianceID, name, roomID string) (passportgrpc.Appliance, error)
}

// Membership is the invite and owner backend the HTTP adapter needs.
type Membership interface {
	CreateInvite(ctx context.Context, apartmentID, userID, kind string) (membershipgrpc.Invite, error)
	PreviewInvite(ctx context.Context, code, userID string) (membershipgrpc.InvitePreview, error)
	AcceptInvite(ctx context.Context, code, userID string) (membershipgrpc.AcceptResult, error)
	TransferOwnership(ctx context.Context, apartmentID, userID, newOwnerID string) error
	RemoveMember(ctx context.Context, apartmentID, userID, memberID string) error
	CloseTenantSide(ctx context.Context, apartmentID, userID string) error
	ListUserApartments(ctx context.Context, userID string) ([]membershipgrpc.UserApartment, error)
}

// Clock supplies the current instant so the default landlord month is testable.
type Clock interface {
	Now() time.Time
}

type utcClock struct{}

func (utcClock) Now() time.Time { return time.Now().UTC() }

// Billing is the entitlement backend the HTTP adapter needs.
type Billing interface {
	GetEntitlement(ctx context.Context, userID string) (billinggrpc.Entitlement, error)
	SubmitPurchase(ctx context.Context, userID, store, receipt string) (billinggrpc.Entitlement, error)
	ApplyStoreNotification(ctx context.Context, store string, payload []byte, secret, authorization string) error
}

// Metering is the meter and reading backend the HTTP adapter needs.
type Metering interface {
	ListMeters(ctx context.Context, userID, apartmentID string) ([]meteringgrpc.Meter, error)
	CreateMeter(ctx context.Context, userID, apartmentID, kind, name string) (meteringgrpc.Meter, error)
	ListReadings(ctx context.Context, userID, apartmentID, meterID string) ([]meteringgrpc.Reading, error)
	GetReading(ctx context.Context, userID, apartmentID, meterID, month string) (meteringgrpc.Reading, error)
	PutReading(ctx context.Context, userID, apartmentID, meterID, month string, value float64, readOn string, photo *meteringgrpc.PhotoIntent) (meteringgrpc.WriteResult, error)
}

// Media is the object completion and download backend the HTTP adapter needs.
type Media interface {
	CompleteObject(ctx context.Context, userID, objectID string) (mediagrpc.Completion, error)
	DownloadObject(ctx context.Context, userID, objectID string) (mediagrpc.Download, error)
}

// Calendar is the month-task backend the HTTP adapter needs.
type Calendar interface {
	ListTasks(ctx context.Context, userID, apartmentID, month string) ([]calendargrpc.Task, error)
	CreateMaintenanceTask(ctx context.Context, userID, apartmentID, title, dueOn string) (calendargrpc.Task, error)
	CompleteMaintenanceTask(ctx context.Context, userID, apartmentID, taskID string) (calendargrpc.Task, error)
}

// Payments is the month-marker backend the HTTP adapter needs.
type Payments interface {
	GetPayment(ctx context.Context, userID, apartmentID, month string) (paymentsgrpc.Payment, error)
	AttachReceipt(ctx context.Context, userID, apartmentID, month, contentType string, byteSize int64) (paymentsgrpc.WriteResult, error)
	SubmitPayment(ctx context.Context, userID, apartmentID, month string) (paymentsgrpc.Payment, error)
	ConfirmPayment(ctx context.Context, userID, apartmentID, month string) (paymentsgrpc.Payment, error)
}

// Documents is the archive backend the HTTP adapter needs.
type Documents interface {
	ListDocuments(ctx context.Context, userID, apartmentID string) ([]documentsgrpc.Document, error)
	CreateDocument(ctx context.Context, userID, apartmentID, title, typ, visibility, expiresOn, contentType string, byteSize int64) (documentsgrpc.WriteResult, error)
	DeleteDocument(ctx context.Context, userID, apartmentID, documentID string) error
}

// History is the Premium feed backend the HTTP adapter needs.
type History interface {
	ListHistory(ctx context.Context, userID, apartmentID string) ([]historygrpc.Entry, error)
}

// Notification is the push-preference backend the HTTP adapter needs.
type Notification interface {
	GetPreferences(ctx context.Context, userID string) (notificationgrpc.Preferences, error)
	UpdatePreferences(ctx context.Context, userID string, patch notificationgrpc.Patch) (notificationgrpc.Preferences, error)
}

var _ StrictServerInterface = (*Server)(nil)

// Server routes each OpenAPI tag. Content, auth, apartment create/list/get,
// rooms, appliances, invites, owner transfer, co-member removal,
// tenant-side closure, billing entitlement and store notifications, meters,
// readings, object download, calendar tasks, notification preferences,
// payments, documents, history, and the landlord month board are live.
type Server struct {
	stories        Stories
	identity       Identity
	passport       Passport
	membership     Membership
	billing        Billing
	metering       Metering
	media          Media
	calendar       Calendar
	notification   Notification
	payments       Payments
	documents      Documents
	history        History
	clock          Clock
	inviteLinkBase string
}

// DefaultInviteLinkBase is the share URL prefix when INVITE_LINK_BASE is unset.
// The phone app registers the kvartirnik scheme in mobile/app.json.
const DefaultInviteLinkBase = "kvartirnik://invites"

func NewServer(
	stories Stories,
	identity Identity,
	passport Passport,
	membership Membership,
	billing Billing,
	metering Metering,
	media Media,
	calendar Calendar,
	notification Notification,
	payments Payments,
	documents Documents,
	history History,
) *Server {
	return NewServerWithClock(
		stories, identity, passport, membership, billing, metering, media,
		calendar, notification, payments, documents, history, utcClock{},
	)
}

// NewServerWithClock is NewServer with a replaceable clock for the landlord month.
func NewServerWithClock(
	stories Stories,
	identity Identity,
	passport Passport,
	membership Membership,
	billing Billing,
	metering Metering,
	media Media,
	calendar Calendar,
	notification Notification,
	payments Payments,
	documents Documents,
	history History,
	clock Clock,
) *Server {
	if clock == nil {
		clock = utcClock{}
	}
	return &Server{
		stories: stories, identity: identity, passport: passport, membership: membership,
		billing: billing, metering: metering, media: media, calendar: calendar, notification: notification,
		payments: payments, documents: documents, history: history, clock: clock,
		inviteLinkBase: DefaultInviteLinkBase,
	}
}

// UseInviteLinkBase sets the prefix used to build Invite.url. Empty keeps the default.
func (s *Server) UseInviteLinkBase(base string) {
	if base != "" {
		s.inviteLinkBase = base
	}
}

// NewHandler wraps the strict server. Internal errors are logged here and
// never leak their text to the client. parser checks the access JWT on every
// route except the public auth posts. store replays Idempotency-Key retries.
func NewHandler(s *Server, parser TokenParser, store idempotency.Store, logger *slog.Logger) http.Handler {
	strict := StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, errNotImplemented) {
				writeError(w, http.StatusNotImplemented, "not_implemented", "not implemented")
				return
			}
			logger.ErrorContext(r.Context(), "request failed",
				"path", r.URL.Path,
				"request_id", reqid.FromContext(r.Context()),
				"err", err,
			)
			writeError(w, http.StatusInternalServerError, "internal", "internal error")
		},
	}
	api := HandlerWithOptions(NewStrictHandlerWithOptions(s, nil, strict), StdHTTPServerOptions{
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		},
	})
	return JSONErrors(RequireAccessToken(parser, idempotency.Middleware(store, UserIDFromContext, rejectNullJSON(rejectUnknownLandlordQuery(api)))))
}

// rejectUnknownLandlordQuery rejects query keys other than month. The operation
// declares that parameter, so extra keys violate the contract.
func rejectUnknownLandlordQuery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/v1/landlord/apartments" {
			for key := range r.URL.Query() {
				if key != "month" {
					writeError(w, http.StatusBadRequest, "bad_request", "unknown query parameter")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// rejectNullJSON rejects a JSON `null` body. encoding/json accepts null into a
// struct, so PATCH preferences would otherwise treat it as an empty patch.
func rejectNullJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil || r.Method == http.MethodGet || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		raw, err := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid body")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid body")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func notFound(code, msg string) NotFoundJSONResponse {
	var e NotFoundJSONResponse
	e.Error.Code = code
	e.Error.Message = msg
	return e
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	var e Error
	e.Error.Code = code
	e.Error.Message = msg
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(e)
}
