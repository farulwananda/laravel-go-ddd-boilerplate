// Package messaging is the outbox that carries messages between modules. A module records a message inside the
// transaction that makes the change, so both commit together; after the commit the relay hands it to each subscribed
// handler on the queue, and each handler changes its own module in its own transaction. No transaction spans two
// modules.
//
// The tables (outbox_messages, processed_messages) have the same shape in every port of this boilerplate, so a module
// rewritten in another language reads outbox_messages by id and records what it handled in processed_messages under
// its own consumer name.
package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/str"
)

// Keep is how long relayed and processed messages are kept before messages:prune deletes them.
const Keep = 30 * 24 * time.Hour

// Message is a fact one module tells the others, stored as JSON so a module in another language can read it too. Its
// fields hold only JSON values (strings, numbers, booleans, lists and objects of them) and public ids, never models.
// A change that breaks readers gets a new name (order.paid.v2), not a new shape.
type Message interface {
	// MessageName is the name on the wire, with its version, such as order.paid.v1.
	MessageName() string
}

// Handler reacts to one message. It runs from the queue at least once: its delivery is recorded in
// processed_messages in the same transaction as its changes, so a retry after a failure runs it again and a repeat
// after success is skipped.
type Handler struct {
	// Consumer names the handler in processed_messages; keep it stable, or handled messages run again.
	Consumer string
	// Message is the name of the message it handles.
	Message string
	handle  func(ctx context.Context, payload []byte) error
}

// Handle subscribes handle, named consumer, to the messages of type M.
func Handle[M Message](consumer string, handle func(ctx context.Context, message M) error) Handler {
	var zero M

	return Handler{
		Consumer: consumer,
		Message:  zero.MessageName(),
		handle: func(ctx context.Context, payload []byte) error {
			var message M
			if err := json.Unmarshal(payload, &message); err != nil {
				return fmt.Errorf("decoding %s for %s: %w", zero.MessageName(), consumer, err)
			}

			return handle(ctx, message)
		},
	}
}

// Jobs are the queued jobs of the outbox, for bootstrap.Options.
var Jobs = []any{Relay{}, Deliver{}}

// Record writes message to the outbox in ctx's transaction and relays it once the transaction commits. Outside a
// transaction it fails: the message would not commit together with the change it reports.
func Record(ctx context.Context, message Message) error {
	name := message.MessageName()
	if !db.InTransaction(ctx) {
		return fmt.Errorf("messaging: record %s inside the transaction that makes the change", name)
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", name, err)
	}
	err = db.Table("outbox_messages").Insert(ctx, db.Values{
		"message_id":  str.ULID(),
		"name":        name,
		"payload":     db.NewJSON(json.RawMessage(payload)),
		"occurred_at": date.Now(ctx).UTC(),
	})
	if err != nil {
		return fmt.Errorf("recording %s: %w", name, err)
	}

	_, err = queue.Dispatch(ctx, Relay{})

	return err
}

// RelayPending hands each message not relayed yet to its handlers' queue and returns how many it relayed. A message
// relayed twice is harmless: each handler skips a message it already processed.
func RelayPending(ctx context.Context) (int, error) {
	handlers := handlersOf(ctx)
	pending := db.Table("outbox_messages").Select("id", "message_id", "name").WhereNull("relayed_at")

	relayed := 0
	for messages, err := range pending.ChunkByID[outboxMessage](ctx, 100, "id") {
		if err != nil {
			return relayed, err
		}
		for _, message := range messages {
			for _, handler := range handlers {
				if handler.Message != message.Name {
					continue
				}
				if _, err := queue.Dispatch(ctx, Deliver{Consumer: handler.Consumer, MessageID: message.MessageID}); err != nil {
					return relayed, err
				}
			}
			_, err := db.Table("outbox_messages").WhereEq("id", message.ID).Update(ctx, db.Values{"relayed_at": date.Now(ctx).UTC()})
			if err != nil {
				return relayed, err
			}
			relayed++
		}
	}

	return relayed, nil
}

// Prune deletes messages relayed and deliveries processed longer than keep ago, and returns how many rows it deleted.
func Prune(ctx context.Context, keep time.Duration) (int64, error) {
	cutoff := date.Now(ctx).Add(-keep).UTC()
	messages, err := db.Table("outbox_messages").WhereLe("relayed_at", cutoff).Delete(ctx)
	if err != nil {
		return 0, err
	}
	processed, err := db.Table("processed_messages").WhereLe("processed_at", cutoff).Delete(ctx)

	return messages + processed, err
}

// Relay is the queued job that runs RelayPending: after every commit that records a message, and every minute
// (messages:relay) for any a commit could not hand over.
type Relay struct{}

func (Relay) JobName() string { return "messages.relay" }

func (Relay) Handle(ctx context.Context) error {
	_, err := RelayPending(ctx)

	return err
}

// Deliver is one handler's delivery of one message.
type Deliver struct {
	Consumer  string
	MessageID string
}

func (Deliver) JobName() string { return "messages.deliver" }

func (Deliver) JobOptions() queue.Options {
	return queue.Options{Tries: 5, Backoff: []time.Duration{10 * time.Second, time.Minute, 5 * time.Minute, 15 * time.Minute}}
}

func (j Deliver) Handle(ctx context.Context) error {
	handler, ok := handlerFor(ctx, j.Consumer)
	if !ok {
		return queue.Fail(fmt.Errorf("messaging: no handler is named %s", j.Consumer))
	}
	message, err := db.Table("outbox_messages").Select("id", "message_id", "name", "payload").
		WhereEq("message_id", j.MessageID).First[outboxMessage](ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		first, err := db.Table("processed_messages").InsertOrIgnore(ctx, db.Values{
			"consumer": j.Consumer, "message_id": j.MessageID, "processed_at": date.Now(ctx).UTC(),
		})
		if err != nil || first == 0 {
			return err
		}

		return handler.handle(ctx, message.Payload.V)
	})
}

type outboxMessage struct {
	ID        int64
	MessageID string
	Name      string
	Payload   db.JSON[json.RawMessage]
}

func handlersOf(ctx context.Context) []Handler {
	return laravel.ServicesOf[interface{ MessageHandlers() []Handler }](ctx).MessageHandlers()
}

func handlerFor(ctx context.Context, consumer string) (Handler, bool) {
	for _, handler := range handlersOf(ctx) {
		if handler.Consumer == consumer {
			return handler, true
		}
	}

	return Handler{}, false
}
