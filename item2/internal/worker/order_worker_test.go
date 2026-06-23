package worker

import (
	"context"
	"errors"
	"testing"

	"coupon-seckill/internal/model"
)

func TestHandleMessageTreatsDuplicateOrderAsSuccess(t *testing.T) {
	repo := &fakeOrderRepo{err: model.ErrDuplicateOrder}
	w := NewOrderWorker(nil, repo, "orders", "g1", "c1")

	err := w.HandleMessage(context.Background(), model.OrderMessage{
		OrderNo: "ORD-1", UserID: 1, CampaignID: 2,
	})
	if err != nil {
		t.Fatalf("HandleMessage() error = %v, want nil", err)
	}
	if repo.calls != 1 {
		t.Fatalf("CreateOrderFromMessage calls = %d, want 1", repo.calls)
	}
}

func TestHandleMessageReturnsUnexpectedError(t *testing.T) {
	repo := &fakeOrderRepo{err: errors.New("db down")}
	w := NewOrderWorker(nil, repo, "orders", "g1", "c1")

	err := w.HandleMessage(context.Background(), model.OrderMessage{
		OrderNo: "ORD-1", UserID: 1, CampaignID: 2,
	})
	if err == nil {
		t.Fatal("HandleMessage() error = nil, want error")
	}
}

type fakeOrderRepo struct {
	calls int
	err   error
}

func (f *fakeOrderRepo) CreateOrderFromMessage(ctx context.Context, msg model.OrderMessage) error {
	f.calls++
	return f.err
}
