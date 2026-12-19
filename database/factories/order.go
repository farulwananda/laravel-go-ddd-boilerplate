package factories

import (
	"time"

	"go.laravel.com/factory"

	authdomain "app/modules/auth/domain"
	"app/modules/order/domain"
)

var order = factory.New(func(fake *factory.Faker) domain.Order {
	now := fake.Now()

	return domain.Order{
		Number:      domain.NewNumber(now),
		Status:      domain.Pending,
		TotalAmount: int64(fake.Number(10, 500)) * 1000,
		ExpiresAt:   now.Add(time.Hour),
	}
})

// OrderFor makes pending orders of customer, due in an hour.
func OrderFor(customer authdomain.User) *factory.Factory[domain.Order] {
	return order.State(func(_ *factory.Faker, o *domain.Order) {
		o.UserID, o.UserPublicID = customer.ID, customer.PublicID
	})
}

func PaidOrder(fake *factory.Faker, o *domain.Order) {
	paidAt := fake.Now()
	o.Status, o.PaidAt = domain.Paid, &paidAt
}

// PastDeadline makes an order whose payment time has passed; a pending one is not yet recorded as expired.
func PastDeadline(fake *factory.Faker, o *domain.Order) {
	o.ExpiresAt = fake.Now().Add(-time.Minute)
}
