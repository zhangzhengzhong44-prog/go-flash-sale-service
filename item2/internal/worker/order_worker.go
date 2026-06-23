package worker

import (
	"context"
	"errors"
	"strconv"
	"time"

	"coupon-seckill/internal/model"

	"github.com/redis/go-redis/v9"
)

type OrderRepository interface {
	CreateOrderFromMessage(ctx context.Context, msg model.OrderMessage) error
}

type OrderWorker struct {
	rdb      *redis.Client
	repo     OrderRepository
	stream   string
	group    string
	consumer string
}

func NewOrderWorker(rdb *redis.Client, repo OrderRepository, stream, group, consumer string) *OrderWorker {
	return &OrderWorker{rdb: rdb, repo: repo, stream: stream, group: group, consumer: consumer}
}

func (w *OrderWorker) EnsureGroup(ctx context.Context) error {
	if w.rdb == nil {
		return nil
	}
	err := w.rdb.XGroupCreateMkStream(ctx, w.stream, w.group, "0").Err()
	if err != nil && !containsBUSYGROUP(err) {
		return err
	}
	return nil
}

func (w *OrderWorker) Run(ctx context.Context) {
	if w.rdb == nil {
		return
	}
	_ = w.EnsureGroup(ctx)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.consumePending(ctx)
		default:
			w.consumeNew(ctx)
		}
	}
}

func (w *OrderWorker) HandleMessage(ctx context.Context, msg model.OrderMessage) error {
	err := w.repo.CreateOrderFromMessage(ctx, msg)
	if errors.Is(err, model.ErrDuplicateOrder) {
		return nil
	}
	return err
}

func (w *OrderWorker) consumeNew(ctx context.Context) {
	streams, err := w.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    w.group,
		Consumer: w.consumer,
		Streams:  []string{w.stream, ">"},
		Count:    10,
		Block:    time.Second,
	}).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return
	}
	w.handleStreams(ctx, streams)
}

func (w *OrderWorker) consumePending(ctx context.Context) {
	pending, err := w.rdb.XPendingExt(ctx, &redis.XPendingExtArgs{
		Stream: w.stream,
		Group:  w.group,
		Start:  "-",
		End:    "+",
		Count:  10,
	}).Result()
	if err != nil {
		return
	}
	for _, item := range pending {
		claimed, err := w.rdb.XClaim(ctx, &redis.XClaimArgs{
			Stream:   w.stream,
			Group:    w.group,
			Consumer: w.consumer,
			MinIdle:  time.Second,
			Messages: []string{item.ID},
		}).Result()
		if err != nil {
			continue
		}
		w.handleMessages(ctx, claimed)
	}
}

func (w *OrderWorker) handleStreams(ctx context.Context, streams []redis.XStream) {
	for _, stream := range streams {
		w.handleMessages(ctx, stream.Messages)
	}
}

func (w *OrderWorker) handleMessages(ctx context.Context, messages []redis.XMessage) {
	for _, message := range messages {
		msg := parseMessage(message.Values)
		if err := w.HandleMessage(ctx, msg); err == nil {
			_ = w.rdb.XAck(ctx, w.stream, w.group, message.ID).Err()
		}
	}
}

func parseMessage(values map[string]any) model.OrderMessage {
	return model.OrderMessage{
		OrderNo:    toString(values["order_no"]),
		UserID:     toInt64(values["user_id"]),
		CampaignID: toInt64(values["campaign_id"]),
	}
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func toInt64(v any) int64 {
	switch value := v.(type) {
	case int64:
		return value
	case int:
		return int64(value)
	case string:
		parsed, _ := strconv.ParseInt(value, 10, 64)
		return parsed
	default:
		return 0
	}
}

func containsBUSYGROUP(err error) bool {
	return err != nil && (err.Error() == "BUSYGROUP Consumer Group name already exists" ||
		len(err.Error()) >= 9 && err.Error()[:9] == "BUSYGROUP")
}
