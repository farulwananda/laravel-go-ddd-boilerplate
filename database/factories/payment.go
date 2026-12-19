package factories

import (
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	orderdomain "app/modules/order/domain"
	"app/modules/payment/domain"
)

var payment = factory.New(func(fake *factory.Faker) domain.Payment {
	bank := domain.BCA
	customerNumber := fmt.Sprintf("%010d", fake.Unique().Number(0, 9_999_999_999))
	vaNumber := "19008" + customerNumber
	expiresAt := fake.Now().Add(time.Hour)

	return domain.Payment{
		Reference: "PAY" + fake.Unique().Alphanumeric(12), Method: domain.VirtualAccount, Bank: &bank,
		Amount: 150000, Status: domain.Pending, VirtualAccountCustomerNumber: &customerNumber,
		VirtualAccountNumber: &vaNumber, ExpiresAt: &expiresAt,
	}
})

// PaymentFor makes pending BCA virtual account payments of order, for its total.
func PaymentFor(order orderdomain.Order) *factory.Factory[domain.Payment] {
	return payment.State(func(_ *factory.Faker, p *domain.Payment) {
		p.OrderID, p.OrderPublicID, p.UserID, p.UserPublicID = order.ID, order.PublicID, order.UserID, order.UserPublicID
		p.Amount = order.TotalAmount
	})
}

// QrisPayment makes a QRIS payment DOKU knows as DOKU-REF-1, created five minutes ago.
func QrisPayment(fake *factory.Faker, p *domain.Payment) {
	createdAt := fake.Now().Add(-5 * time.Minute)
	p.Method, p.Bank, p.VirtualAccountCustomerNumber, p.VirtualAccountNumber = domain.Qris, nil, nil, nil
	p.GatewayPayload = new(db.NewJSON(domain.Payload{"referenceNo": "DOKU-REF-1"}))
	p.CreatedAt = createdAt
}
