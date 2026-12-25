package domain

// Kind is a calendar task type. Document reminders stay off the public list.
type Kind string

const (
	KindReading     Kind = "reading"
	KindPayment     Kind = "payment"
	KindMaintenance Kind = "maintenance"
	KindDocument    Kind = "document"
)

// Status is open until the month fact arrives or the reminder is withdrawn.
type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

// Task is one apartment calendar item.
type Task struct {
	ID          TaskID
	ApartmentID ApartmentID
	Kind        Kind
	Status      Status
	Month       Month
	DueOn       Date
	MeterID     MeterID
	DocumentID  DocumentID
	Title       string
}

// PushType maps a task kind onto the FR-13 switch.
func PushType(kind Kind) string {
	switch kind {
	case KindReading:
		return "readings"
	case KindPayment:
		return "payments"
	case KindMaintenance:
		return "maintenance"
	case KindDocument:
		return "document_deadlines"
	default:
		return ""
	}
}

// DocumentFact is the inbox view of document.dated.
type DocumentFact struct {
	DocumentID       DocumentID
	ApartmentID      ApartmentID
	ExpiresOn        Date
	Visibility       string
	AuthorUserID     UserID
	AuthorRole       Role
	TenantGeneration int
	Deleted          bool
}

const (
	VisibilityBoth    = "both_sides"
	VisibilityOwnSide = "own_side"
)
