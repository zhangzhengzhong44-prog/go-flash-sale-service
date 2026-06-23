package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"coupon-seckill/internal/model"
)

func TestHealth(t *testing.T) {
	router := NewRouter(&fakeStore{}, &fakeSeckill{})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestCORSPreflightAllowsSeparatedFrontend(t *testing.T) {
	router := NewRouter(&fakeStore{}, &fakeSeckill{})

	req := httptest.NewRequest(http.MethodOptions, "/api/campaigns", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
	}
}

func TestCreateCampaign(t *testing.T) {
	router := NewRouter(&fakeStore{}, &fakeSeckill{})
	body := bytes.NewBufferString(`{"name":"618 coupon","stock":10}`)

	req := httptest.NewRequest(http.MethodPost, "/api/campaigns", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s, want 201", rec.Code, rec.Body.String())
	}
}

func TestSeckillMapsDuplicateOrder(t *testing.T) {
	router := NewRouter(&fakeStore{}, &fakeSeckill{reserveErr: model.ErrDuplicateOrder})
	body := bytes.NewBufferString(`{"user_id":99}`)

	req := httptest.NewRequest(http.MethodPost, "/api/campaigns/7/seckill", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body = %s, want 409", rec.Code, rec.Body.String())
	}
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["code"] != "duplicate_order" {
		t.Fatalf("code = %v, want duplicate_order", got["code"])
	}
}

func TestSeckillMapsOutOfStock(t *testing.T) {
	router := NewRouter(&fakeStore{}, &fakeSeckill{reserveErr: model.ErrOutOfStock})
	body := bytes.NewBufferString(`{"user_id":99}`)

	req := httptest.NewRequest(http.MethodPost, "/api/campaigns/7/seckill", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body = %s, want 409", rec.Code, rec.Body.String())
	}
}

type fakeStore struct{}

func (f *fakeStore) CreateCampaign(ctx context.Context, c model.Campaign) (int64, error) {
	return 7, nil
}

func (f *fakeStore) GetCampaign(ctx context.Context, id int64) (model.Campaign, error) {
	return model.Campaign{ID: id, Name: "coupon", Stock: 10}, nil
}

func (f *fakeStore) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	return model.Order{ID: id, OrderNo: "ORD-1"}, nil
}

func (f *fakeStore) ListUserOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	return []model.Order{{ID: 1, UserID: userID}}, nil
}

type fakeSeckill struct {
	reserveErr error
}

func (f *fakeSeckill) Preheat(ctx context.Context, campaignID int64, stock int) error {
	return nil
}

func (f *fakeSeckill) Reserve(ctx context.Context, userID, campaignID int64) (model.SeckillResult, error) {
	if f.reserveErr != nil {
		return model.SeckillResult{}, f.reserveErr
	}
	return model.SeckillResult{OrderNo: "ORD-1", Status: "processing"}, nil
}

var _ = time.Second
var _ = errors.Is
