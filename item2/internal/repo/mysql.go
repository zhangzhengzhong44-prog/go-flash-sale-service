package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"coupon-seckill/internal/model"

	"github.com/go-sql-driver/mysql"
)

type MySQLRepo struct {
	db *sql.DB
}

func NewMySQLRepo(db *sql.DB) *MySQLRepo {
	return &MySQLRepo{db: db}
}

func (r *MySQLRepo) CreateCampaign(ctx context.Context, c model.Campaign) (int64, error) {
	start := sql.NullTime{Time: c.StartTime, Valid: !c.StartTime.IsZero()}
	end := sql.NullTime{Time: c.EndTime, Valid: !c.EndTime.IsZero()}
	res, err := r.db.ExecContext(ctx, `
INSERT INTO campaigns(name, stock, status, start_time, end_time)
VALUES(?, ?, ?, ?, ?)`,
		c.Name, c.Stock, defaultStatus(c.Status), start, end)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *MySQLRepo) GetCampaign(ctx context.Context, id int64) (model.Campaign, error) {
	var c model.Campaign
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, stock, status, COALESCE(start_time, created_at), COALESCE(end_time, created_at), created_at, updated_at
FROM campaigns WHERE id = ?`, id).Scan(
		&c.ID, &c.Name, &c.Stock, &c.Status, &c.StartTime, &c.EndTime, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Campaign{}, model.ErrNotFound
	}
	return c, err
}

func (r *MySQLRepo) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	var o model.Order
	err := r.db.QueryRowContext(ctx, `
SELECT id, order_no, user_id, campaign_id, status, created_at, updated_at
FROM orders WHERE id = ?`, id).Scan(
		&o.ID, &o.OrderNo, &o.UserID, &o.CampaignID, &o.Status, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Order{}, model.ErrNotFound
	}
	return o, err
}

func (r *MySQLRepo) ListUserOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, order_no, user_id, campaign_id, status, created_at, updated_at
FROM orders WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.OrderNo, &o.UserID, &o.CampaignID, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *MySQLRepo) CreateOrderFromMessage(ctx context.Context, msg model.OrderMessage) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO orders(order_no, user_id, campaign_id, status)
VALUES(?, ?, ?, 'created')`, msg.OrderNo, msg.UserID, msg.CampaignID)
	if isDuplicate(err) {
		return model.ErrDuplicateOrder
	}
	if err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET stock = stock - 1 WHERE id = ? AND stock > 0`, msg.CampaignID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return model.ErrOutOfStock
	}
	return tx.Commit()
}

func RunMigration(ctx context.Context, db *sql.DB, sqlText string) error {
	if sqlText == "" {
		return fmt.Errorf("migration sql is empty")
	}
	_, err := db.ExecContext(ctx, sqlText)
	return err
}

func defaultStatus(status string) string {
	if status == "" {
		return "active"
	}
	return status
}

func isDuplicate(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
