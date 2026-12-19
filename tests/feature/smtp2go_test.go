package feature_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"

	"app/tests"
)

type receiptMail struct{}

func (receiptMail) Build() mail.Message {
	return mail.Message{
		CC:          []mail.Address{mail.Addr("cc@example.com")},
		BCC:         []mail.Address{mail.Addr("bcc@example.com")},
		Subject:     "Pembayaran berhasil",
		HTML:        "<p>Halo</p>",
		Attachments: []mail.Attachment{mail.AttachData([]byte("isi"), "nota.txt").WithMime("text/plain")},
	}
}

func smtp2goApp(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"SMTP2GO_API_KEY": "api-test-key", "MAIL_FROM_ADDRESS": "noreply@example.com", "MAIL_FROM_NAME": "Toko",
	}))
}

func TestSMTP2GOSendsWithTheAPIKey(t *testing.T) {
	client := smtp2goApp(t)
	api := httpclienttest.New(client).Respond("api.smtp2go.com/*", httpclienttest.JSON(map[string]any{
		"request_id": "r1", "data": map[string]any{"succeeded": 1, "failed": 0, "email_id": "e1"},
	}))

	err := mail.Use("smtp2go").To(mail.Addr("budi@example.com", "Budi")).Send(client.Context(), receiptMail{})
	if err != nil {
		t.Fatal(err)
	}

	api.AssertSent(func(req *httpclienttest.Request) bool {
		body, _ := req.JSON[map[string]any]()
		attachments, _ := body["attachments"].([]any)
		first, _ := attachments[0].(map[string]any)

		return req.URL == "https://api.smtp2go.com/v3/email/send" &&
			req.HasHeader("X-Smtp2go-Api-Key", "api-test-key") &&
			body["sender"] == `"Toko" <noreply@example.com>` &&
			body["to"].([]any)[0] == `"Budi" <budi@example.com>` &&
			body["cc"].([]any)[0] == "cc@example.com" &&
			body["bcc"].([]any)[0] == "bcc@example.com" &&
			body["subject"] == "Pembayaran berhasil" &&
			body["html_body"] == "<p>Halo</p>" &&
			len(attachments) == 1 && first["filename"] == "nota.txt" &&
			first["fileblob"] == base64.StdEncoding.EncodeToString([]byte("isi")) && first["mimetype"] == "text/plain"
	})
}

func TestSMTP2GORejectionsFailTheSend(t *testing.T) {
	client := smtp2goApp(t)
	httpclienttest.New(client).Respond("api.smtp2go.com/*", httpclienttest.JSON(map[string]any{
		"data": map[string]any{"error_code": "E_ApiResponseCodes.API_EXCEPTION", "error": "Invalid API key"},
	}).WithStatus(401))

	err := mail.Use("smtp2go").To(mail.Addr("budi@example.com")).Send(client.Context(), receiptMail{})
	if err == nil || !strings.Contains(err.Error(), "Invalid API key") {
		t.Fatalf("want an Invalid API key error, got %v", err)
	}
}

func TestSMTP2GODeliveringToNobodyFailsTheSend(t *testing.T) {
	client := smtp2goApp(t)
	httpclienttest.New(client).Respond("api.smtp2go.com/*", httpclienttest.JSON(map[string]any{
		"data": map[string]any{"succeeded": 0, "failed": 1, "failures": []string{"budi@example.com"}},
	}))

	if err := mail.Use("smtp2go").To(mail.Addr("budi@example.com")).Send(client.Context(), receiptMail{}); err == nil {
		t.Fatal("want an error when SMTP2GO delivers to nobody")
	}
}
