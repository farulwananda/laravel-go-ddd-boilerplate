package feature_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	ordermodule "app/modules/order"
	orderapp "app/modules/order/application"
	order "app/modules/order/domain"
	paymentmodule "app/modules/payment"
	paymentapp "app/modules/payment/application"
	payment "app/modules/payment/domain"
	"app/shared/messaging"
	"app/tests"
)

func pendingPayment(client *laraveltest.Client) payment.Payment {
	unpaid := client.Create(factories.OrderFor(client.Create(factories.User)), func(o *order.Order) { o.TotalAmount = 150000 })

	return client.Create(factories.PaymentFor(unpaid))
}

func settle(t *testing.T, client *laraveltest.Client, p payment.Payment) {
	t.Helper()
	if _, _, err := paymentapp.Settle(client.Context(), p.Reference, p.Amount); err != nil {
		t.Fatal(err)
	}
}

type outboxRow struct {
	Name    string
	Payload db.JSON[map[string]any]
}

func TestModuleMessagesAreVersionedJSONWithPublicIDs(t *testing.T) {
	client := tests.App(t)
	mailtest.New(client)
	pending := pendingPayment(client)

	settle(t, client, pending)

	rows, err := db.Table("outbox_messages").Select("name", "payload").OrderBy("id").Get[outboxRow](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []outboxRow{
		{Name: "payment.succeeded.v1", Payload: db.NewJSON(map[string]any{"order_id": pending.OrderPublicID, "payment_id": pending.PublicID})},
		{Name: "order.paid.v1", Payload: db.NewJSON(map[string]any{"order_id": pending.OrderPublicID})},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("outbox = %+v, want %+v", rows, want)
	}
	unrelayed, err := db.Table("outbox_messages").WhereNull("relayed_at").Count(client.Context())
	if err != nil || unrelayed != 0 {
		t.Errorf("unrelayed messages = %d (%v), want 0", unrelayed, err)
	}
}

func TestEachMessageReadsBackFromItsOwnPayload(t *testing.T) {
	roundTrip[paymentmodule.PaymentSucceeded](t,
		paymentmodule.PaymentSucceeded{OrderID: "01jfx3k9q2m8zb7t4r6wn5yh0c", PaymentID: "01jfx3k9q2m8zb7t4r6wn5yh0d"},
		`{"order_id":"01jfx3k9q2m8zb7t4r6wn5yh0c","payment_id":"01jfx3k9q2m8zb7t4r6wn5yh0d"}`)
	roundTrip[ordermodule.OrderPaid](t,
		ordermodule.OrderPaid{OrderID: "01jfx3k9q2m8zb7t4r6wn5yh0c"},
		`{"order_id":"01jfx3k9q2m8zb7t4r6wn5yh0c"}`)
	roundTrip[ordermodule.OrderExpired](t,
		ordermodule.OrderExpired{OrderID: "01jfx3k9q2m8zb7t4r6wn5yh0c", Lines: []ordermodule.ExpiredLine{{ProductID: "01jfx3k9q2m8zb7t4r6wn5yh0e", Quantity: 2}}},
		`{"order_id":"01jfx3k9q2m8zb7t4r6wn5yh0c","lines":[{"product_id":"01jfx3k9q2m8zb7t4r6wn5yh0e","quantity":2}]}`)
}

func roundTrip[M messaging.Message](t *testing.T, message M, payload string) {
	t.Helper()
	encoded, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != payload {
		t.Errorf("%s payload = %s, want %s", message.MessageName(), encoded, payload)
	}
	var decoded M
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, message) {
		t.Errorf("%s read back as %+v, want %+v", message.MessageName(), decoded, message)
	}
}

func TestAMessageRelayedAgainIsHandledOnce(t *testing.T) {
	client := tests.App(t)
	emails := mailtest.New(client)
	settle(t, client, pendingPayment(client))

	if _, err := db.Table("outbox_messages").Update(client.Context(), db.Values{"relayed_at": nil}); err != nil {
		t.Fatal(err)
	}
	client.Command("messages:relay").AssertSuccessful().AssertErrorOutputContains("Relayed 2 message(s).")

	emails.AssertSentTimes[orderapp.OrderPaidMail](1)
	client.AssertDatabaseCount("processed_messages", 2)
}

func TestTheNextRelayDeliversAMessageTheCommitCouldNotHandOver(t *testing.T) {
	client := tests.App(t)
	emails := mailtest.New(client)
	queuetest.New(client, queuetest.Only(messaging.Relay{}))
	pending := pendingPayment(client)

	settle(t, client, pending)
	client.AssertDatabaseHas("orders", db.Values{"id": pending.OrderID, "status": "pending"})

	client.Command("messages:relay").AssertSuccessful()
	// The order's own message was recorded by that delivery, after the faked relay: the next run sends it...
	client.Command("messages:relay").AssertSuccessful()

	client.AssertDatabaseHas("orders", db.Values{"id": pending.OrderID, "status": "paid"})
	emails.AssertSentTimes[orderapp.OrderPaidMail](1)
}

func TestAMessageIsRecordedOnlyInsideATransaction(t *testing.T) {
	client := tests.App(t)

	if err := messaging.Record(client.Context(), ordermodule.OrderPaid{OrderID: "01jfx3k9q2m8zb7t4r6wn5yh0c"}); err == nil {
		t.Error("recording outside a transaction succeeded, want an error")
	}
	client.AssertDatabaseCount("outbox_messages", 0)
}

func TestPruningMessagesKeepsTheLast30Days(t *testing.T) {
	client := tests.App(t)
	mailtest.New(client)
	settle(t, client, pendingPayment(client))

	client.Travel(29 * 24 * time.Hour)
	client.Command("messages:prune").AssertSuccessful().AssertErrorOutputContains("Deleted 0 message row(s).")

	client.Travel(2 * 24 * time.Hour)
	client.Command("messages:prune").AssertSuccessful().AssertErrorOutputContains("Deleted 4 message row(s).")
	client.AssertDatabaseCount("outbox_messages", 0)
	client.AssertDatabaseCount("processed_messages", 0)
}
