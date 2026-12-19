// Package listeners lists every event listener. Laravel calls only the listeners listed here.
package listeners

import (
	"slices"

	catalogapp "app/modules/catalog/application"
	orderapp "app/modules/order/application"
	paymentapp "app/modules/payment/application"
)

var All = slices.Concat(
	catalogapp.Listeners,
	orderapp.Listeners,
	paymentapp.Listeners,
)
