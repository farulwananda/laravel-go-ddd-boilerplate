package application

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/modules/auth"
	"app/modules/order"
	"app/modules/order/domain"
)

// Listeners email the customer a receipt once an order is paid. The email is queued, so a slow mail server never
// holds up the payment notification.
var Listeners = []laravel.Listener{
	laravel.ListenQueued(queueOrderPaidEmail),
}

func queueOrderPaidEmail(e order.OrderPaid) SendOrderPaidEmail {
	return SendOrderPaidEmail{OrderID: e.OrderID}
}

// SendOrderPaidEmail is the queued job that sends OrderPaidMail.
type SendOrderPaidEmail struct {
	OrderID int64
}

func (SendOrderPaidEmail) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}

func (j SendOrderPaidEmail) Handle(ctx context.Context) error {
	paid, err := model.Query[domain.Order]().With("items").Find(ctx, j.OrderID)
	if err != nil {
		return err
	}
	customer, err := auth.FindCustomer(ctx, paid.UserID)
	if err != nil {
		return err
	}

	return mail.To(mail.Addr(customer.Email)).Send(ctx, NewOrderPaidMail(paid, customer.Name))
}

// OrderPaidMail is the receipt of a paid order. Amounts and times are formatted for Indonesian readers.
type OrderPaidMail struct {
	Number       string
	CustomerName string
	Items        []OrderPaidLine
	Total        string
	PaidAt       string
}

type OrderPaidLine struct {
	Name     string
	Quantity int
	Subtotal string
}

func NewOrderPaidMail(paid domain.Order, customerName string) OrderPaidMail {
	lines := make([]OrderPaidLine, 0, len(paid.Items))
	for _, item := range paid.Items {
		lines = append(lines, OrderPaidLine{Name: item.ProductName, Quantity: item.Quantity, Subtotal: rupiah(item.Subtotal)})
	}
	paidAt := ""
	if paid.PaidAt != nil {
		paidAt = jakartaTime(*paid.PaidAt)
	}

	return OrderPaidMail{
		Number: paid.Number, CustomerName: customerName, Items: lines, Total: rupiah(paid.TotalAmount), PaidAt: paidAt,
	}
}

func (m OrderPaidMail) Build() mail.Message {
	return mail.Message{
		Subject: "Pembayaran pesanan " + m.Number + " berhasil",
		View:    "mails.order-paid",
		Data:    m,
	}
}

// rupiah formats an amount as Rp85.000.
func rupiah(amount int64) string {
	digits := strconv.FormatInt(amount, 10)
	var grouped strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(digit)
	}

	return "Rp" + grouped.String()
}

var months = [...]string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

// jakarta is Western Indonesia Time (UTC+7, no daylight saving), fixed so the receipt needs no time zone database.
var jakarta = time.FixedZone("WIB", 7*60*60)

// jakartaTime formats t as 19 Desember 2026, 14.05 WIB.
func jakartaTime(t time.Time) string {
	t = t.In(jakarta)

	return fmt.Sprintf("%d %s %d, %02d.%02d WIB", t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}
