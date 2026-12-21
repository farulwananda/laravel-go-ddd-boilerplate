// Package payment is the public surface of the Payment module: its permission and its message. Its implementation
// lives in the module's subpackages.
package payment

const PermissionView = "payments.view"

// PaymentSucceeded is the message payment.succeeded.v1: the gateway took the money for an order.
type PaymentSucceeded struct {
	OrderID   string `json:"order_id"`
	PaymentID string `json:"payment_id"`
}

func (PaymentSucceeded) MessageName() string { return "payment.succeeded.v1" }
