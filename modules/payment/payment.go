// Package payment is the public surface of the Payment module: its permission and its event. Its implementation
// lives in the module's subpackages.
package payment

const PermissionView = "payments.view"

// PaymentSucceeded is dispatched once a payment for an order has been settled.
type PaymentSucceeded struct {
	OrderID int64
}
