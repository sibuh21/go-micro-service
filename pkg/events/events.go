package events

// Shared event topics and exchanges
const (
	TopicReceivableReceipt = "receivable.payment.receipt"
	TopicPayableReceipt    = "payable.payment.receipt"
	ExchangeFinance       = "finance_events"
)

// ReceiptEvent is the shared structure for all financial receipt events.
// It unifies data from Receivable and Payable services to be consumed by Finance.
type ReceiptEvent struct {
	ReceiptID   string  `json:"receipt_id"`
	AccountID   string  `json:"account_id"`
	Amount      float64 `json:"amount"`
	CustomerID  string  `json:"customer_id,omitempty"`
	VendorID    string  `json:"vendor_id,omitempty"`
	Description string  `json:"description"`
	EventType   string  `json:"event_type"` // e.g., TopicReceivableReceipt
}
