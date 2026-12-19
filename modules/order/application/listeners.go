package application

import laravel "go.laravel.com"

var Listeners = []laravel.Listener{
	// The receipt email is queued, so a slow mail server never holds up the payment notification.
	laravel.ListenQueued(queueOrderPaidEmail),
}
