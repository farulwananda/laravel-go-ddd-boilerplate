// Package smtp2go is the `smtp2go` mailer: it sends through the SMTP2GO HTTP API with an API key
// (https://developers.smtp2go.com/docs/send-an-email). A failed send returns an error, so a queued email is retried.
package smtp2go

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
)

// Endpoint is SMTP2GO's send API.
const Endpoint = "https://api.smtp2go.com/v3/email/send"

// Transport sends email with an API key from the SMTP2GO dashboard (Sending > API Keys) that has the "Emails"
// permission.
type Transport struct {
	APIKey string
}

type file struct {
	Filename string `json:"filename"`
	Fileblob string `json:"fileblob"`
	Mimetype string `json:"mimetype"`
}

type header struct {
	Header string `json:"header"`
	Value  string `json:"value"`
}

type payload struct {
	Sender        string   `json:"sender"`
	To            []string `json:"to"`
	CC            []string `json:"cc,omitempty"`
	BCC           []string `json:"bcc,omitempty"`
	Subject       string   `json:"subject"`
	HTMLBody      string   `json:"html_body,omitempty"`
	TextBody      string   `json:"text_body,omitempty"`
	CustomHeaders []header `json:"custom_headers,omitempty"`
	Attachments   []file   `json:"attachments,omitempty"`
	Inlines       []file   `json:"inlines,omitempty"`
}

type answer struct {
	Data struct {
		Succeeded int             `json:"succeeded"`
		Error     string          `json:"error"`
		Failures  json.RawMessage `json:"failures"`
		EmailID   string          `json:"email_id"`
	} `json:"data"`
}

func (t Transport) Send(ctx context.Context, email *mail.Email) error {
	body := payload{
		Sender: email.From.String(), To: addresses(email.To), CC: addresses(email.CC), BCC: addresses(email.BCC),
		Subject: email.Subject, HTMLBody: email.HTML, TextBody: email.Text,
	}
	for _, replyTo := range email.ReplyTo {
		body.CustomHeaders = append(body.CustomHeaders, header{Header: "Reply-To", Value: replyTo.String()})
	}
	for _, attachment := range email.Attachments {
		data, err := attachment.Read(ctx)
		if err != nil {
			return err
		}
		if id := attachment.ContentID(); id != "" {
			body.Inlines = append(body.Inlines, file{Filename: id, Fileblob: base64.StdEncoding.EncodeToString(data), Mimetype: attachment.ContentType()})
			continue
		}
		body.Attachments = append(body.Attachments, file{
			Filename: attachment.Name(), Fileblob: base64.StdEncoding.EncodeToString(data), Mimetype: attachment.ContentType(),
		})
	}

	response, err := httpclient.Header("X-Smtp2go-Api-Key", t.APIKey).
		AcceptJSON().
		Timeout(30*time.Second).
		JSON(body).
		Post(ctx, Endpoint)
	if err != nil {
		return fmt.Errorf("SMTP2GO could not be reached: %w", err)
	}

	result, _ := response.JSON[answer]()
	if response.Failed() || result.Data.Succeeded < 1 {
		reason := result.Data.Error
		if reason == "" {
			reason = string(result.Data.Failures)
		}
		if reason == "" {
			reason = "unknown error"
		}
		sendErr := fmt.Errorf("SMTP2GO did not send the email (HTTP %d): %s", response.Status, reason)
		if response.ClientError() {
			// A rejected key or payload fails the same way on retry; EnsureSuccessful marks it permanent.
			return fmt.Errorf("%w: %w", sendErr, response.EnsureSuccessful())
		}

		return sendErr
	}

	return nil
}

func addresses(list []mail.Address) []string {
	formatted := make([]string, 0, len(list))
	for _, address := range list {
		formatted = append(formatted, address.String())
	}

	return formatted
}
