package buffer

type EventType string

const (
	EventUserCreated      EventType = "talabat.auth.user.created.v1"
	EventUserUpdated      EventType = "talabat.auth.user.updated.v1"
	EventUserDeleted      EventType = "talabat.auth.user.deleted.v1"
	EventPaymentAttempted EventType = "talabat.payment.attempted.v1"
	EventPaymentSucceeded EventType = "talabat.payment.succeeded.v1"
	EventPaymentFailed    EventType = "talabat.payment.failed.v1"
	EventInventoryChanged EventType = "talabat.inventory.changed.v1"
	EventUploadCompleted  EventType = "talabat.upload.completed.v1"
	EventOrderCreated     EventType = "talabat.order.created.v1"
)

type UserCreatedPayload struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type PaymentPayload struct {
	PaymentID string `json:"payment_id"`
	UserID    string `json:"user_id,omitempty"`
	OrderID   string `json:"order_id,omitempty"`
	Status    string `json:"status"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

type InventoryChangedPayload struct {
	ProductID string `json:"product_id"`
	Quantity  int64  `json:"quantity"`
	Reason    string `json:"reason"`
}

type UploadCompletedPayload struct {
	UploadID string `json:"upload_id"`
	OwnerID  string `json:"owner_id"`
	Key      string `json:"key"`
	URL      string `json:"url"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size"`
}
