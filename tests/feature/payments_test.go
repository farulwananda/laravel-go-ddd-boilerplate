package feature_test

import (
	"bytes"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/modules/auth/domain"
	orderapp "app/modules/order/application"
	order "app/modules/order/domain"
	payment "app/modules/payment/domain"
	"app/tests"
)

const dokuSecret = "test-client-secret"

// dokuSandbox is an app pointed at the DOKU sandbox with a throwaway RSA key; it returns the key's public half.
func dokuSandbox(t *testing.T) (*laraveltest.Client, *rsa.PublicKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	client := tests.App(t, laraveltest.Env(map[string]string{
		"DOKU_BASE_URL":                  "https://api-sandbox.doku.com",
		"DOKU_CLIENT_ID":                 "BRN-TEST",
		"DOKU_CLIENT_SECRET":             dokuSecret,
		"DOKU_PRIVATE_KEY_PATH":          string(pemKey),
		"DOKU_VA_BCA_PARTNER_SERVICE_ID": "19008",
		"DOKU_QRIS_MERCHANT_ID":          "M001",
		"DOKU_QRIS_TERMINAL_ID":          "T001",
		"DOKU_QRIS_POSTAL_CODE":          "12345",
	}))

	return client, &key.PublicKey
}

// fakeDoku answers the B2B token endpoint, then transaction for every other call.
func fakeDoku(client *laraveltest.Client, transaction any) *httpclienttest.Fake {
	return httpclienttest.New(client).
		Respond("*/authorization/v1/access-token/b2b", httpclienttest.JSON(map[string]string{
			"responseCode": "2007300", "accessToken": "b2b-token", "expiresIn": "900",
		})).
		Respond("*", httpclienttest.JSON(transaction))
}

// snapSignature is DOKU's symmetric signature written out from DOKU's docs, independent of package doku:
// base64(HMAC-SHA512(secret, "POST:path:token:hex(sha256(body)):timestamp")).
func snapSignature(path, token string, body []byte, stamp string) string {
	bodyHash := sha256.Sum256(body)
	mac := hmac.New(sha512.New, []byte(dokuSecret))
	mac.Write([]byte("POST:" + path + ":" + token + ":" + hex.EncodeToString(bodyHash[:]) + ":" + stamp))

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func sentTo(path string) func(*httpclienttest.Request) bool {
	return func(req *httpclienttest.Request) bool { return strings.HasSuffix(req.URL, path) }
}

func TestCreatingABCAVirtualAccountSendsSignedSNAPRequests(t *testing.T) {
	client, publicKey := dokuSandbox(t)
	customer := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(customer), func(o *order.Order) { o.TotalAmount = 150000 })
	gateway := fakeDoku(client, map[string]any{"responseCode": "2002700", "virtualAccountData": map[string]any{
		"virtualAccountNo": "   190080000000001", "expiredDate": "2030-01-01T10:00:00+07:00",
	}})

	tests.SignIn(t, client, customer).
		PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "virtual_account", "bank": "bca"}).
		AssertCreated().
		AssertJSONPath("message", "Pembayaran berhasil dibuat.").
		AssertJSONPath("data.status", "pending").
		AssertJSONPath("data.virtual_account_number", "190080000000001").
		AssertJSONPath("data.amount", 150000).
		AssertJSONPath("data.expires_at", "2030-01-01T03:00:00+00:00")

	gateway.AssertSent(func(req *httpclienttest.Request) bool {
		if !sentTo("/access-token/b2b")(req) {
			return false
		}
		signature, _ := base64.StdEncoding.DecodeString(req.Header.Get("X-Signature"))
		digest := sha256.Sum256([]byte("BRN-TEST|" + req.Header.Get("X-Timestamp")))

		return rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, digest[:], signature) == nil
	})
	gateway.AssertSent(func(req *httpclienttest.Request) bool {
		if !sentTo("/transfer-va/create-va")(req) {
			return false
		}
		body, _ := req.JSON[map[string]any]()
		expected := snapSignature("/virtual-accounts/bi-snap-va/v1.1/transfer-va/create-va", "b2b-token", req.Body,
			req.Header.Get("X-Timestamp"))
		info, _ := body["additionalInfo"].(map[string]any)
		total, _ := body["totalAmount"].(map[string]any)

		return req.Header.Get("X-Signature") == expected &&
			info["channel"] == "VIRTUAL_ACCOUNT_BCA" &&
			total["value"] == "150000.00" && total["currency"] == "IDR" &&
			body["partnerServiceId"] == "   19008"
	})
}

func TestEachVirtualAccountGetsARandomCustomerNumber(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	orders := client.CreateMany(2, factories.OrderFor(customer))
	gateway := fakeDoku(client, map[string]any{"responseCode": "2002700", "virtualAccountData": map[string]any{
		"virtualAccountNo": "   190080000000001",
	}})

	for _, unpaid := range orders {
		tests.SignIn(t, client, customer).
			PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "virtual_account", "bank": "bca"}).
			AssertCreated()
	}

	var numbers []string
	for _, req := range gateway.Sent() {
		if !sentTo("/transfer-va/create-va")(req) {
			continue
		}
		body, _ := req.JSON[map[string]any]()
		number, _ := body["customerNo"].(string)
		if !regexp.MustCompile(`^\d{10}$`).MatchString(number) || body["virtualAccountNo"] != "   19008"+number {
			t.Errorf("customerNo %q is not 10 digits or does not end the virtual account number", number)
		}
		numbers = append(numbers, number)
	}
	if len(numbers) != 2 || numbers[0] == numbers[1] {
		t.Fatalf("want two different customer numbers, got %v", numbers)
	}
}

func TestCreatingAQrisPayment(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(customer))
	fakeDoku(client, map[string]any{"responseCode": "2004700", "qrContent": "00020101021226..."})

	tests.SignIn(t, client, customer).
		PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "qris"}).
		AssertCreated().
		AssertJSONPath("data.qr_content", "00020101021226...").
		AssertJSONPath("data.bank", nil)
}

func TestPaymentMethodsAreValidated(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(customer))
	signedIn := tests.SignIn(t, client, customer)

	signedIn.PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "virtual_account"}).
		AssertUnprocessable().
		AssertJSONPath("data.bank.0", "Bank wajib diisi.")
	signedIn.PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "qris", "bank": "bca"}).
		AssertUnprocessable().
		AssertJSONPath("data.bank.0", "Bank tidak boleh diisi.")
	signedIn.PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "cash"}).
		AssertUnprocessable().
		AssertJSONPath("data.method.0", "Metode pembayaran yang dipilih tidak tersedia.")
}

func TestAPendingPaymentIsReused(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(customer))
	existing := client.Create(factories.PaymentFor(unpaid))
	gateway := httpclienttest.New(client)

	tests.SignIn(t, client, customer).
		PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "virtual_account", "bank": "bca"}).
		AssertCreated().
		AssertJSONPath("data.id", existing.PublicID)
	gateway.AssertNothingSent()
}

func TestOnlyTheCustomersUnpaidOrdersCanBePaid(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	someoneElses := client.Create(factories.OrderFor(client.Create(factories.User)))
	paid := client.Create(factories.OrderFor(customer).State(factories.PaidOrder))
	late := client.Create(factories.OrderFor(customer).State(factories.PastDeadline))
	signedIn := tests.SignIn(t, client, customer)

	signedIn.PostJSON("/api/v1/orders/"+someoneElses.PublicID+"/payments", map[string]any{"method": "qris"}).
		AssertUnprocessable().
		AssertJSONPath("data.order.0", "Pesanan tidak ditemukan.")
	signedIn.PostJSON("/api/v1/orders/"+paid.PublicID+"/payments", map[string]any{"method": "qris"}).
		AssertUnprocessable().
		AssertJSONPath("data.order.0", "Pesanan "+paid.Number+" sudah dibayar dan tidak bisa dibayar.")
	signedIn.PostJSON("/api/v1/orders/"+late.PublicID+"/payments", map[string]any{"method": "qris"}).
		AssertUnprocessable().
		AssertJSONPath("data.order.0", "Pesanan "+late.Number+" sudah kedaluwarsa dan tidak bisa dibayar.")
}

func TestARefusedPaymentIsMarkedFailedAndAnswers502(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(customer))
	fakeDoku(client, map[string]any{"responseCode": "4002701", "responseMessage": "Invalid Field Format"})

	tests.SignIn(t, client, customer).
		PostJSON("/api/v1/orders/"+unpaid.PublicID+"/payments", map[string]any{"method": "virtual_account", "bank": "bca"}).
		AssertStatus(http.StatusBadGateway).
		AssertJSONPath("message", "Layanan pembayaran sedang gangguan. Coba lagi beberapa saat lagi.")
	client.AssertDatabaseHas("payments", db.Values{"order_id": unpaid.ID, "status": "failed"})
}

func TestCustomersSeeOnlyTheirOwnPayments(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	theirs := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(customer))))
	someoneElses := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))))

	tests.SignIn(t, client, customer).GetJSON("/api/v1/payments/" + theirs.PublicID).AssertOK()
	tests.SignIn(t, client, customer).GetJSON("/api/v1/payments/" + someoneElses.PublicID).AssertForbidden()
}

func TestStaffSeeTheGatewayPayloadOnlyOnThePaymentDetail(t *testing.T) {
	client, _ := dokuSandbox(t)
	admin := tests.SignIn(t, client, client.Create(factories.WithRole(domain.Admin)))
	shown := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))),
		func(p *payment.Payment) {
			p.GatewayPayload = new(db.NewJSON(payment.Payload{"responseCode": "2002700"}))
		})

	admin.GetJSON("/api/backoffice/v1/payments").AssertOK().AssertJSONMissingPath("data.0.gateway_payload")
	admin.GetJSON("/api/backoffice/v1/payments/"+shown.PublicID).
		AssertOK().
		AssertJSONPath("data.gateway_payload.responseCode", "2002700")
	admin.GetJSON("/api/backoffice/v1/payments?status=paid").AssertJSONCount("data", 0)
}

const vaNotificationPath = "/api/webhooks/doku/virtual-account/notification"

// sendVANotification posts a DOKU notification signed with the test secret, or with signature when it is set.
func sendVANotification(t *testing.T, client *laraveltest.Client, body map[string]any, signature string) *webtest.Response {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Now().Format("2006-01-02T15:04:05-07:00")
	if signature == "" {
		signature = snapSignature(vaNotificationPath, "doku-token", payload, stamp)
	}

	request, _ := http.NewRequest(http.MethodPost, vaNotificationPath, bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", "Bearer doku-token")
	request.Header.Set("X-Timestamp", stamp)
	request.Header.Set("X-Signature", signature)
	request.Header.Set("X-Partner-Id", "BRN-TEST")

	return client.Do(request)
}

func vaNotification(reference string, amount string) map[string]any {
	return map[string]any{
		"partnerServiceId": "   19008", "customerNo": "0000000001", "virtualAccountNo": "   190080000000001",
		"virtualAccountName": "Budi", "trxId": reference, "paymentRequestId": "PRQ-1",
		"paidAmount":     map[string]any{"value": amount, "currency": "IDR"},
		"additionalInfo": map[string]any{"channel": "VIRTUAL_ACCOUNT_BCA"},
	}
}

func TestAValidNotificationSettlesThePaymentAndTheOrder(t *testing.T) {
	client, _ := dokuSandbox(t)
	emails := mailtest.New(client)
	customer := client.Create(factories.User)
	unpaid := client.Create(factories.OrderFor(customer), func(o *order.Order) { o.TotalAmount = 150000 })
	pending := client.Create(factories.PaymentFor(unpaid), func(p *payment.Payment) { p.Reference = "ORD-REF-1" })

	sendVANotification(t, client, vaNotification("ORD-REF-1", "150000.00"), "").
		AssertOK().
		AssertJSONPath("responseCode", "2002500").
		AssertJSONPath("virtualAccountData.paymentRequestId", "PRQ-1")

	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "paid"})
	client.AssertDatabaseHas("orders", db.Values{"id": unpaid.ID, "status": "paid"})
	sendVANotification(t, client, vaNotification("ORD-REF-1", "150000.00"), "").AssertOK()
	emails.AssertSentTimes[orderapp.OrderPaidMail](1)
}

func TestANotificationNeedsNoAppKeyButAValidSignature(t *testing.T) {
	client, _ := dokuSandbox(t)
	pending := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))),
		func(p *payment.Payment) { p.Reference = "ORD-REF-1" })

	sendVANotification(t, client.WithHeader("X-Api-Key", ""), vaNotification("ORD-REF-1", "150000.00"), "forged").
		AssertUnauthorized().
		AssertJSONPath("responseCode", "4012500")
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "pending"})
}

func TestANotificationWithAnotherAmountIsRefused(t *testing.T) {
	client, _ := dokuSandbox(t)
	pending := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))),
		func(p *payment.Payment) { p.Reference = "ORD-REF-1" })

	sendVANotification(t, client, vaNotification("ORD-REF-1", "1000.00"), "").
		AssertNotFound().
		AssertJSONPath("responseCode", "4042512")
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "pending"})
}

func TestANotificationWithAnUnreadableAmountIsRefusedAsMalformed(t *testing.T) {
	client, _ := dokuSandbox(t)
	pending := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))),
		func(p *payment.Payment) { p.Reference = "ORD-REF-1" })
	body := vaNotification("ORD-REF-1", "")
	body["paidAmount"] = map[string]any{"value": 150000, "currency": "IDR"}

	sendVANotification(t, client, body, "").
		AssertBadRequest().
		AssertJSONPath("responseCode", "4002501")
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "pending"})
}

func TestTheStatusCheckSettlesAPaidQrisPaymentAndEmailsTheCustomer(t *testing.T) {
	client, _ := dokuSandbox(t)
	emails := mailtest.New(client)
	customer := client.Create(factories.User, func(u *domain.User) { u.Email = "budi@example.com" })
	unpaid := client.Create(factories.OrderFor(customer), func(o *order.Order) { o.TotalAmount = 150000 })
	pending := client.Create(factories.PaymentFor(unpaid).State(factories.QrisPayment))
	gateway := fakeDoku(client, map[string]any{"responseCode": "2005100", "latestTransactionStatus": "00"})

	client.Command("payments:check-pending").AssertSuccessful().AssertErrorOutputContains("Settled 1 payment(s), expired 0.")

	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "paid"})
	client.AssertDatabaseHas("orders", db.Values{"id": unpaid.ID, "status": "paid"})
	gateway.AssertSent(func(req *httpclienttest.Request) bool {
		body, _ := req.JSON[map[string]any]()
		return sentTo("/snap-adapter/b2b/v1.0/qr/qr-mpm-query")(req) &&
			body["originalReferenceNo"] == "DOKU-REF-1" && body["originalPartnerReferenceNo"] == pending.Reference
	})
	emails.AssertSent(func(m orderapp.OrderPaidMail, email *mail.Email) bool {
		return email.HasTo("budi@example.com") && m.Number == unpaid.Number
	})
}

func TestAnUnpaidPaymentStaysPendingUntilItExpires(t *testing.T) {
	client, _ := dokuSandbox(t)
	pending := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))).
		State(factories.QrisPayment), func(p *payment.Payment) { p.ExpiresAt = new(time.Now().Add(30 * time.Minute)) })
	fakeDoku(client, map[string]any{"responseCode": "2005100", "latestTransactionStatus": "03"})

	client.Command("payments:check-pending").AssertSuccessful()
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "pending"})

	client.Travel(31 * time.Minute)
	client.Command("payments:check-pending").AssertErrorOutputContains("Settled 0 payment(s), expired 1.")
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "expired"})
}

func TestAnExpiredPaymentIsCheckedForAnHourAfterItsExpiry(t *testing.T) {
	client, _ := dokuSandbox(t)
	customer := client.Create(factories.User)
	late := client.Create(factories.OrderFor(customer).State(factories.PastDeadline), func(o *order.Order) { o.TotalAmount = 150000 })
	recent := client.Create(factories.PaymentFor(late).State(factories.QrisPayment), func(p *payment.Payment) {
		p.Status, p.ExpiresAt = payment.Expired, new(time.Now().Add(-20*time.Minute))
	})
	old := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(customer))).State(factories.QrisPayment),
		func(p *payment.Payment) {
			p.Status, p.ExpiresAt = payment.Expired, new(time.Now().Add(-61*time.Minute))
		})
	fakeDoku(client, map[string]any{"responseCode": "2005100", "latestTransactionStatus": "00"})

	client.Command("payments:check-pending").AssertErrorOutputContains("Settled 1 payment(s), expired 0.")

	client.AssertDatabaseHas("payments", db.Values{"id": recent.ID, "status": "paid"})
	client.AssertDatabaseHas("orders", db.Values{"id": late.ID, "status": "paid"})
	client.AssertDatabaseHas("payments", db.Values{"id": old.ID, "status": "expired"})
}

func TestAVirtualAccountCountsAsPaidOnlyWithAPaymentRequestID(t *testing.T) {
	client, _ := dokuSandbox(t)
	va := map[string]any{"partnerServiceId": "   19008", "customerNo": "0000000001", "virtualAccountNo": "   190080000000001"}
	pending := client.Create(factories.PaymentFor(client.Create(factories.OrderFor(client.Create(factories.User)))),
		func(p *payment.Payment) {
			p.GatewayPayload = new(db.NewJSON(payment.Payload{"virtualAccountData": va}))
			p.CreatedAt = time.Now().Add(-5 * time.Minute)
		})
	with := func(extra map[string]any) map[string]any {
		data := map[string]any{}
		for k, v := range va {
			data[k] = v
		}
		for k, v := range extra {
			data[k] = v
		}
		return map[string]any{"responseCode": "2002600", "virtualAccountData": data}
	}
	gateway := httpclienttest.New(client).
		Respond("*/authorization/v1/access-token/b2b", httpclienttest.JSON(map[string]string{"responseCode": "2007300", "accessToken": "b2b-token"})).
		Respond("*/orders/v1.0/transfer-va/status", httpclienttest.NewSequence(
			httpclienttest.JSON(with(map[string]any{"paymentFlagReason": map[string]any{"english": "Pending"}})),
			httpclienttest.JSON(with(map[string]any{"paymentRequestId": "PRQ-9", "paymentFlagReason": map[string]any{"english": "Success"}})),
		))

	client.Command("payments:check-pending").AssertSuccessful()
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "pending"})
	gateway.AssertSent(func(req *httpclienttest.Request) bool {
		body, _ := req.JSON[map[string]any]()
		return sentTo("/orders/v1.0/transfer-va/status")(req) && body["virtualAccountNo"] == "   190080000000001"
	})

	client.Command("payments:check-pending").AssertSuccessful()
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "paid"})
}

func TestTheStatusCheckSkipsYoungPaymentsAndSurvivesGatewayErrors(t *testing.T) {
	client, _ := dokuSandbox(t)
	newOrder := func() order.Order { return client.Create(factories.OrderFor(client.Create(factories.User))) }
	young := client.Create(factories.PaymentFor(newOrder()).State(factories.QrisPayment), func(p *payment.Payment) { p.CreatedAt = time.Now() })
	old := client.Create(factories.PaymentFor(newOrder()).State(factories.QrisPayment))
	gateway := fakeDoku(client, map[string]any{"responseCode": "5005100", "responseMessage": "General Error"})

	client.Command("payments:check-pending").AssertSuccessful()

	client.AssertDatabaseHas("payments", db.Values{"id": young.ID, "status": "pending"})
	client.AssertDatabaseHas("payments", db.Values{"id": old.ID, "status": "pending"})
	gateway.AssertSentCount(2)
}

func TestExpiringAnOrderExpiresItsPendingPayments(t *testing.T) {
	client, _ := dokuSandbox(t)
	unpaid := client.Create(factories.OrderFor(client.Create(factories.User)))
	pending := client.Create(factories.PaymentFor(unpaid))

	client.Travel(2 * time.Hour)
	client.Command("orders:expire").AssertSuccessful()

	client.AssertDatabaseHas("orders", db.Values{"id": unpaid.ID, "status": "expired"})
	client.AssertDatabaseHas("payments", db.Values{"id": pending.ID, "status": "expired"})
}
