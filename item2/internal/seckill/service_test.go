package seckill

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"coupon-seckill/internal/model"

	"github.com/redis/go-redis/v9"
)

func TestReserveSucceedsOnceThenRejectsDuplicate(t *testing.T) {
	rdb := newFakeRedis(2)
	svc := NewService(rdb, "orders")

	res, err := svc.Reserve(context.Background(), 42, 7)
	if err != nil {
		t.Fatalf("Reserve() error = %v", err)
	}
	if res.OrderNo == "" {
		t.Fatal("expected generated order number")
	}
	if rdb.stock != 1 {
		t.Fatalf("stock = %d, want 1", rdb.stock)
	}
	if len(rdb.stream) != 1 {
		t.Fatalf("stream messages = %d, want 1", len(rdb.stream))
	}

	_, err = svc.Reserve(context.Background(), 42, 7)
	if !errors.Is(err, model.ErrDuplicateOrder) {
		t.Fatalf("second Reserve() error = %v, want duplicate", err)
	}
	if rdb.stock != 1 {
		t.Fatalf("stock changed after duplicate: %d", rdb.stock)
	}
}

func TestReserveRejectsOutOfStock(t *testing.T) {
	rdb := newFakeRedis(0)
	svc := NewService(rdb, "orders")

	_, err := svc.Reserve(context.Background(), 42, 7)
	if !errors.Is(err, model.ErrOutOfStock) {
		t.Fatalf("Reserve() error = %v, want out of stock", err)
	}
	if len(rdb.stream) != 0 {
		t.Fatalf("stream messages = %d, want 0", len(rdb.stream))
	}
}

type fakeRedis struct {
	stock  int
	users  map[string]bool
	stream []map[string]any
}

func newFakeRedis(stock int) *fakeRedis {
	return &fakeRedis{stock: stock, users: map[string]bool{}}
}

func (f *fakeRedis) ScriptLoad(ctx context.Context, script string) *redis.StringCmd {
	return redis.NewStringResult("sha", nil)
}

func (f *fakeRedis) EvalSha(ctx context.Context, sha string, keys []string, args ...any) *redis.Cmd {
	userID := args[0].(int64)
	orderNo := args[2].(string)
	userKey := keys[1] + ":" + strconv.FormatInt(userID, 10)
	if f.users[userKey] {
		return redis.NewCmdResult(int64(2), nil)
	}
	if f.stock <= 0 {
		return redis.NewCmdResult(int64(1), nil)
	}
	f.stock--
	f.users[userKey] = true
	f.stream = append(f.stream, map[string]any{
		"user_id":     args[0],
		"campaign_id": args[1],
		"order_no":    orderNo,
	})
	return redis.NewCmdResult(int64(0), nil)
}

func (f *fakeRedis) Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd {
	return redis.NewStatusResult("OK", nil)
}
