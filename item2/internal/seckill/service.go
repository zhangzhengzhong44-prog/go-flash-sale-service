package seckill

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"coupon-seckill/internal/model"

	"github.com/redis/go-redis/v9"
)

const reserveScript = `
local stock = redis.call("GET", KEYS[1])
if not stock then
  return 3
end
if tonumber(stock) <= 0 then
  return 1
end
if redis.call("SISMEMBER", KEYS[2], ARGV[1]) == 1 then
  return 2
end
redis.call("DECR", KEYS[1])
redis.call("SADD", KEYS[2], ARGV[1])
redis.call("XADD", KEYS[3], "*", "user_id", ARGV[1], "campaign_id", ARGV[2], "order_no", ARGV[3])
return 0
`

type RedisClient interface {
	ScriptLoad(ctx context.Context, script string) *redis.StringCmd
	EvalSha(ctx context.Context, sha string, keys []string, args ...any) *redis.Cmd
	Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
}

type Service struct {
	rdb        RedisClient
	streamName string
	sha        string
}

func NewService(rdb RedisClient, streamName string) *Service {
	return &Service{rdb: rdb, streamName: streamName}
}

func (s *Service) Preheat(ctx context.Context, campaignID int64, stock int) error {
	return s.rdb.Set(ctx, stockKey(campaignID), stock, 0).Err()
}

func (s *Service) Reserve(ctx context.Context, userID, campaignID int64) (model.SeckillResult, error) {
	if s.sha == "" {
		sha, err := s.rdb.ScriptLoad(ctx, reserveScript).Result()
		if err != nil {
			return model.SeckillResult{}, err
		}
		s.sha = sha
	}

	orderNo := fmt.Sprintf("ORD%d%d", time.Now().UnixNano(), userID)
	keys := []string{stockKey(campaignID), userKey(campaignID), s.streamName}
	cmd := s.rdb.EvalSha(ctx, s.sha, keys, userID, campaignID, orderNo)
	code, err := cmd.Int64()
	if err != nil {
		return model.SeckillResult{}, err
	}

	switch code {
	case 0:
		return model.SeckillResult{OrderNo: orderNo, Status: "processing"}, nil
	case 1:
		return model.SeckillResult{}, model.ErrOutOfStock
	case 2:
		return model.SeckillResult{}, model.ErrDuplicateOrder
	case 3:
		return model.SeckillResult{}, model.ErrStockNotPreheated
	default:
		return model.SeckillResult{}, fmt.Errorf("unexpected lua result: %d", code)
	}
}

func stockKey(campaignID int64) string {
	return "campaign:stock:" + strconv.FormatInt(campaignID, 10)
}

func userKey(campaignID int64) string {
	return "campaign:users:" + strconv.FormatInt(campaignID, 10)
}
