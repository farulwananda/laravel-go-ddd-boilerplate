// Package doku is the payment gateway of DOKU's Direct API over SNAP (the Bank Indonesia standard).
//
// See https://developers.doku.com/accept-payments/direct-api/snap/integration-guide/virtual-account and
// https://developers.doku.com/accept-payments/direct-api/snap/integration-guide/qris
package doku

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"app/modules/payment/domain"
)

const (
	tokenPath        = "/authorization/v1/access-token/b2b"
	tokenCacheKey    = "doku:b2b-access-token"
	createVAPath     = "/virtual-accounts/bi-snap-va/v1.1/transfer-va/create-va"
	generateQrisPath = "/snap-adapter/b2b/v1.0/qr/qr-mpm-generate"
	checkVAPath      = "/orders/v1.0/transfer-va/status"
	queryQrisPath    = "/snap-adapter/b2b/v1.0/qr/qr-mpm-query"
	// transactionSuccess is the SNAP latestTransactionStatus of a successful transaction.
	transactionSuccess = "00"
)

// Config holds the DOKU credentials (DOKU_* in .env).
type Config struct {
	BaseURL              string
	ClientID             string
	ClientSecret         string
	PrivateKey           string // PEM, or the path of a PEM file
	PrivateKeyPassphrase string
	// PartnerServiceIDs holds the partner service id of each bank's virtual accounts.
	PartnerServiceIDs map[domain.Bank]string
	QrisMerchantID    string
	QrisTerminalID    string
	QrisPostalCode    string
}

type Gateway struct {
	config Config
}

func New(config Config) *Gateway {
	return &Gateway{config: config}
}

var _ domain.Gateway = (*Gateway)(nil)

// wib is Western Indonesia Time, the zone of DOKU's timestamps.
var wib = time.FixedZone("WIB", 7*60*60)

func timestamp(t time.Time) string {
	return t.In(wib).Format("2006-01-02T15:04:05-07:00")
}

func amount(rupiah int64) map[string]string {
	return map[string]string{"value": fmt.Sprintf("%d.00", rupiah), "currency": "IDR"}
}

var channels = map[domain.Bank]string{
	domain.BCA:     "VIRTUAL_ACCOUNT_BCA",
	domain.BRI:     "VIRTUAL_ACCOUNT_BRI",
	domain.Mandiri: "VIRTUAL_ACCOUNT_BANK_MANDIRI",
	domain.BNI:     "VIRTUAL_ACCOUNT_BNI",
}

func (g *Gateway) CreateVirtualAccount(ctx context.Context, request domain.VirtualAccountRequest) (domain.Instruction, error) {
	serviceID := g.config.PartnerServiceIDs[request.Bank]
	if serviceID == "" {
		return domain.Instruction{}, &domain.GatewayError{Message: "DOKU partner service id for " + string(request.Bank) + " is not configured."}
	}
	partnerServiceID := fmt.Sprintf("%8s", serviceID)
	name := []rune(request.CustomerName)
	if len(name) > 255 {
		name = name[:255]
	}

	response, err := g.transaction(ctx, createVAPath, map[string]any{
		"partnerServiceId":    partnerServiceID,
		"customerNo":          request.CustomerNumber,
		"virtualAccountNo":    partnerServiceID + request.CustomerNumber,
		"virtualAccountName":  string(name),
		"virtualAccountEmail": request.CustomerEmail,
		"trxId":               request.Reference,
		"totalAmount":         amount(request.Amount),
		"additionalInfo": map[string]any{
			"channel":              channels[request.Bank],
			"virtualAccountConfig": map[string]any{"reusableStatus": false},
		},
		"virtualAccountTrxType": "C",
		"expiredDate":           timestamp(request.ExpiresAt),
	})
	if err != nil {
		return domain.Instruction{}, err
	}

	data, _ := response["virtualAccountData"].(map[string]any)
	number := strings.TrimSpace(text(data["virtualAccountNo"]))
	if number == "" {
		return domain.Instruction{}, &domain.GatewayError{Message: "DOKU returned no virtual account number."}
	}
	expiresAt := request.ExpiresAt
	if parsed, err := time.Parse(time.RFC3339, text(data["expiredDate"])); err == nil {
		expiresAt = parsed
	}

	return domain.Instruction{VirtualAccountNumber: &number, ExpiresAt: expiresAt, Payload: response}, nil
}

func (g *Gateway) CreateQris(ctx context.Context, request domain.QrisRequest) (domain.Instruction, error) {
	response, err := g.transaction(ctx, generateQrisPath, map[string]any{
		"partnerReferenceNo": request.Reference,
		"amount":             amount(request.Amount),
		"merchantId":         g.config.QrisMerchantID,
		"terminalId":         g.config.QrisTerminalID,
		"validityPeriod":     timestamp(request.ExpiresAt),
		"additionalInfo":     map[string]any{"postalCode": g.config.QrisPostalCode, "feeType": "1"},
	})
	if err != nil {
		return domain.Instruction{}, err
	}

	content := text(response["qrContent"])
	if content == "" {
		return domain.Instruction{}, &domain.GatewayError{Message: "DOKU returned no QRIS content."}
	}

	return domain.Instruction{QrContent: &content, ExpiresAt: request.ExpiresAt, Payload: response}, nil
}

// HasBeenPaid asks DOKU about payment. QRIS: latestTransactionStatus "00" is paid. VA: DOKU documents only unpaid
// answers (paymentFlagReason.english "Pending"); paymentRequestId is "mandatory if payment happened", so a VA counts
// as paid only with that id and a reason other than Pending. Confirm against a paid sandbox VA before relying on it.
//
// See https://developers.doku.com/get-started-with-doku-api/check-status-api/snap
func (g *Gateway) HasBeenPaid(ctx context.Context, payment domain.Payment) (bool, error) {
	created := payment.Payload()

	if payment.Method == domain.Qris {
		reference := text(created["referenceNo"])
		if reference == "" {
			return false, &domain.GatewayError{Message: "Payment " + payment.Reference + " has no DOKU QRIS reference."}
		}
		response, err := g.transaction(ctx, queryQrisPath, map[string]any{
			"originalReferenceNo":        reference,
			"originalPartnerReferenceNo": payment.Reference,
			"serviceCode":                "47",
			"merchantId":                 g.config.QrisMerchantID,
		})
		if err != nil {
			return false, err
		}

		return text(response["latestTransactionStatus"]) == transactionSuccess, nil
	}

	va, ok := created["virtualAccountData"].(map[string]any)
	if !ok {
		return false, &domain.GatewayError{Message: "Payment " + payment.Reference + " has no DOKU virtual account data."}
	}
	response, err := g.transaction(ctx, checkVAPath, map[string]any{
		"partnerServiceId": text(va["partnerServiceId"]),
		"customerNo":       text(va["customerNo"]),
		"virtualAccountNo": text(va["virtualAccountNo"]),
		"additionalInfo":   map[string]any{},
	})
	if err != nil {
		return false, err
	}

	data, _ := response["virtualAccountData"].(map[string]any)
	reason := "Pending"
	if flag, ok := data["paymentFlagReason"].(map[string]any); ok && text(flag["english"]) != "" {
		reason = text(flag["english"])
	}

	return text(data["paymentRequestId"]) != "" && !strings.EqualFold(reason, "Pending"), nil
}

var bearer = regexp.MustCompile(`(?i)^Bearer\s+`)

// ValidNotificationSignature checks the X-SIGNATURE of a notification against the body as sent and, minified, as
// DOKU may have signed it.
func (g *Gateway) ValidNotificationSignature(method, path string, header http.Header, body []byte) bool {
	signature := header.Get("X-Signature")
	stamp := header.Get("X-Timestamp")
	accessToken := strings.TrimSpace(bearer.ReplaceAllString(header.Get("Authorization"), ""))
	if signature == "" || stamp == "" || g.config.ClientSecret == "" || !json.Valid(body) {
		return false
	}

	bodies := [][]byte{body}
	var decoded any
	if json.Unmarshal(body, &decoded) == nil {
		if minified, err := Minify(decoded); err == nil {
			bodies = append(bodies, minified)
		}
	}

	for _, candidate := range bodies {
		expected := TransactionSignature(method, path, accessToken, candidate, stamp, g.config.ClientSecret)
		if hmac.Equal([]byte(expected), []byte(signature)) {
			return true
		}
	}

	return false
}

// transaction sends a signed SNAP transaction and returns DOKU's answer.
func (g *Gateway) transaction(ctx context.Context, path string, body map[string]any) (map[string]any, error) {
	accessToken, err := g.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	stamp := timestamp(now)
	payload, err := Minify(body)
	if err != nil {
		return nil, err
	}

	response, err := g.send(ctx, path, payload, map[string]string{
		"Authorization": "Bearer " + accessToken,
		"X-TIMESTAMP":   stamp,
		"X-SIGNATURE":   TransactionSignature(http.MethodPost, path, accessToken, payload, stamp, g.config.ClientSecret),
		"X-PARTNER-ID":  g.config.ClientID,
		"X-EXTERNAL-ID": now.In(wib).Format("20060102150405") + fmt.Sprintf("%06d", 100000+rand.IntN(900000)),
		"CHANNEL-ID":    "H2H",
	})
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(text(response["responseCode"]), "200") {
		return nil, &domain.GatewayError{Message: "DOKU rejected the request: " + text(response["responseMessage"])}
	}

	return response, nil
}

// accessToken returns the B2B access token, cached until a minute before the expiresIn DOKU gives it.
func (g *Gateway) accessToken(ctx context.Context) (string, error) {
	store := cache.Use("")
	if cached, ok, err := store.Get[string](ctx, tokenCacheKey); err == nil && ok && cached != "" {
		return cached, nil
	}

	key, err := parsePrivateKey(g.config.PrivateKey, g.config.PrivateKeyPassphrase)
	if err != nil {
		return "", &domain.GatewayError{Message: err.Error(), Err: err}
	}
	stamp := timestamp(date.Now(ctx))
	signature, err := AccessTokenSignature(g.config.ClientID, stamp, key)
	if err != nil {
		return "", &domain.GatewayError{Message: "Signing the DOKU access token request failed.", Err: err}
	}
	payload, _ := Minify(map[string]string{"grantType": "client_credentials"})

	response, err := g.send(ctx, tokenPath, payload, map[string]string{
		"X-CLIENT-KEY": g.config.ClientID,
		"X-TIMESTAMP":  stamp,
		"X-SIGNATURE":  signature,
	})
	if err != nil {
		return "", err
	}
	token := text(response["accessToken"])
	if token == "" {
		return "", &domain.GatewayError{Message: "DOKU returned no access token: " + text(response["responseMessage"])}
	}

	expiresIn, err := strconv.Atoi(text(response["expiresIn"]))
	if err != nil {
		expiresIn = 900
	}
	if ttl := time.Duration(expiresIn-60) * time.Second; ttl > 0 {
		_ = store.Put(ctx, tokenCacheKey, token, ttl)
	}

	return token, nil
}

func (g *Gateway) send(ctx context.Context, path string, payload []byte, headers map[string]string) (map[string]any, error) {
	response, err := httpclient.BaseURL(g.config.BaseURL).
		AcceptJSON().
		Timeout(30*time.Second).
		Headers(headers).
		Body(payload, "application/json").
		Post(ctx, path)
	if err != nil {
		return nil, &domain.GatewayError{Message: "DOKU is unreachable.", Err: err}
	}

	decoded, err := response.JSON[map[string]any]()
	if err != nil {
		return nil, &domain.GatewayError{Message: "DOKU answered with something other than JSON: " + response.Text(), Err: err}
	}

	return decoded, nil
}

// text reads a JSON value as text; DOKU sends codes as strings, but a number is read too.
func text(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%v", v)
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}
