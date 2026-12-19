// Package webhooks is the Payment module's webhook channel: payment notifications from DOKU. They carry DOKU's own
// signature instead of the app key.
package webhooks

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/payment/application"
	"app/shared/api"
)

func Routes(route *routing.Router) {
	// The signature covers the body exactly as DOKU sent it, so input normalization must not rewrite it.
	route.Post("/doku/virtual-account/notification", dokuVirtualAccountNotification).
		Without(api.NormalizeInput{}).
		Name("doku.virtual-account.notification")
}

type vaNotification struct {
	PartnerServiceID   string          `json:"partnerServiceId"`
	CustomerNo         string          `json:"customerNo"`
	VirtualAccountNo   string          `json:"virtualAccountNo"`
	VirtualAccountName string          `json:"virtualAccountName"`
	TrxID              string          `json:"trxId"`
	PaymentRequestID   string          `json:"paymentRequestId"`
	PaidAmount         json.RawMessage `json:"paidAmount"`
}

// dokuVirtualAccountNotification settles a virtual account payment. Register this URL in the DOKU dashboard.
// Answers follow DOKU's SNAP format, not the API envelope.
//
// See https://developers.doku.com/accept-payments/direct-api/snap/integration-guide/virtual-account/bca-virtual-account
func dokuVirtualAccountNotification(r *web.Request) *web.Response {
	body, err := r.PeekBody(int(r.Limits().Body))
	if err != nil {
		return web.Fail(err)
	}
	gateway := application.SettingsFrom(r).Gateway
	if !gateway.ValidNotificationSignature(r.Method, r.URL.Path, r.Header, body) {
		return web.JSON(map[string]string{"responseCode": "4012500", "responseMessage": "Unauthorized. Signature"}).
			WithStatus(http.StatusUnauthorized)
	}

	var notification vaNotification
	_ = json.Unmarshal(body, &notification)
	var paid struct {
		Value string `json:"value"`
	}
	_ = json.Unmarshal(notification.PaidAmount, &paid)
	value, _ := strconv.ParseFloat(paid.Value, 64)

	_, found, err := application.Settle(r, notification.TrxID, int64(math.Round(value)))
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.JSON(map[string]string{"responseCode": "4042512", "responseMessage": "Invalid Bill/Virtual Account"}).
			WithStatus(http.StatusNotFound)
	}

	return web.JSON(map[string]any{
		"responseCode":    "2002500",
		"responseMessage": "Success",
		"virtualAccountData": map[string]any{
			"partnerServiceId":   notification.PartnerServiceID,
			"customerNo":         notification.CustomerNo,
			"virtualAccountNo":   notification.VirtualAccountNo,
			"virtualAccountName": notification.VirtualAccountName,
			"paymentRequestId":   notification.PaymentRequestID,
			"paidAmount":         notification.PaidAmount,
		},
	})
}
