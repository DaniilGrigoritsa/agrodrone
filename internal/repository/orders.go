package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"errors"
	"time"

	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type OrdersRepository struct {
	db *database.Database
}

func NewOrdersRepository(db *database.Database) *OrdersRepository {
	return &OrdersRepository{db: db}
}

func (r *OrdersRepository) CreateOrder(ctx context.Context, order *models.Order) (*models.Order, error) {
	query, args, err := sq.Insert("orders").
		Columns(
			"contractor_id",
			"type_process_id",
			"status",
			"data_start",
			"data_end",
			"materials_provided",
			"order_type",
		).
		Values(
			order.ContractorID,
			order.TypeProcessID,
			order.Status,
			order.StartDate,
			order.EndDate,
			order.MaterialsProvided,
			order.OrderType,
		).
		Suffix("RETURNING id, created_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (r *OrdersRepository) GetOrderByID(ctx context.Context, id uint64) (*models.Order, error) {
	query, args, err := sq.Select(
		"id",
		"contractor_id",
		"type_process_id",
		"status",
		"created_at",
		"data_start",
		"data_end",
		"materials_provided",
		"manager_id",
		"operator_id",
		"order_type",
	).
		From("orders").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var order models.Order
	var managerID sql.NullInt64
	var operatorID sql.NullInt64
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&order.ID,
		&order.ContractorID,
		&order.TypeProcessID,
		&order.Status,
		&order.CreatedAt,
		&order.StartDate,
		&order.EndDate,
		&order.MaterialsProvided,
		&managerID,
		&operatorID,
		&order.OrderType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if managerID.Valid {
		val := uint64(managerID.Int64)
		order.ManagerID = &val
	} else {
		order.ManagerID = nil
	}
	if operatorID.Valid {
		val := uint64(operatorID.Int64)
		order.OperatorID = &val
	} else {
		order.OperatorID = nil
	}

	return &order, nil
}

func (r *OrdersRepository) UpdateOrder(ctx context.Context, order *models.Order) error {
	query, args, err := sq.Update("orders").
		Set("contractor_id", order.ContractorID).
		Set("type_process_id", order.TypeProcessID).
		Set("data_start", order.StartDate).
		Set("data_end", order.EndDate).
		Set("materials_provided", order.MaterialsProvided).
		Where(sq.Eq{"id": order.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *OrdersRepository) UpdateOrderStatus(ctx context.Context, order *models.Order) error {
	query, args, err := sq.Update("orders").
		Set("status", order.Status).
		Where(sq.Eq{"id": order.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *OrdersRepository) UpdateOrderManagerAndOperator(ctx context.Context, order *models.Order) error {
	query, args, err := sq.Update("orders").
		Set("manager_id", order.ManagerID).
		Set("operator_id", order.OperatorID).
		Where(sq.Eq{"id": order.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *OrdersRepository) DeleteOrderByID(ctx context.Context, id uint64) error {
	query, args, err := sq.Delete("orders").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *OrdersRepository) ListOrders(ctx context.Context, limit, offset uint64) ([]*models.Order, error) {
	query, args, err := sq.Select(
		"id",
		"contractor_id",
		"type_process_id",
		"status",
		"created_at",
		"data_start",
		"data_end",
		"materials_provided",
		"manager_id",
		"operator_id",
		"order_type",
	).
		From("orders").
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var o models.Order
		var managerID sql.NullInt64
		var operatorID sql.NullInt64
		if err := rows.Scan(
			&o.ID,
			&o.ContractorID,
			&o.TypeProcessID,
			&o.Status,
			&o.CreatedAt,
			&o.StartDate,
			&o.EndDate,
			&o.MaterialsProvided,
			&managerID,
			&operatorID,
			&o.OrderType,
		); err != nil {
			return nil, err
		}

		if managerID.Valid {
			val := uint64(managerID.Int64)
			o.ManagerID = &val
		} else {
			o.ManagerID = nil
		}
		if operatorID.Valid {
			val := uint64(operatorID.Int64)
			o.OperatorID = &val
		} else {
			o.OperatorID = nil
		}

		orders = append(orders, &o)
	}

	return orders, nil
}

func (r *OrdersRepository) ListContractorOrders(ctx context.Context, contractorID uint64) ([]*models.Order, error) {
	query, args, err := sq.Select(
		"id",
		"contractor_id",
		"type_process_id",
		"status",
		"created_at",
		"data_start",
		"data_end",
		"materials_provided",
		"manager_id",
		"operator_id",
		"order_type",
	).
		From("orders").
		Where(sq.Eq{"contractor_id": contractorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var o models.Order
		var managerID sql.NullInt64
		var operatorID sql.NullInt64
		if err := rows.Scan(
			&o.ID,
			&o.ContractorID,
			&o.TypeProcessID,
			&o.Status,
			&o.CreatedAt,
			&o.StartDate,
			&o.EndDate,
			&o.MaterialsProvided,
			&managerID,
			&operatorID,
			&o.OrderType,
		); err != nil {
			return nil, err
		}

		if managerID.Valid {
			val := uint64(managerID.Int64)
			o.ManagerID = &val
		} else {
			o.ManagerID = nil
		}
		if operatorID.Valid {
			val := uint64(operatorID.Int64)
			o.OperatorID = &val
		} else {
			o.OperatorID = nil
		}

		orders = append(orders, &o)
	}

	return orders, nil
}

func (r *OrdersRepository) AddFieldToOrder(ctx context.Context, orderID, fieldID uint64) error {
	query, args, err := sq.Insert("field_orders").
		Columns("field_id", "order_id").
		Values(fieldID, orderID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	return err
}

func (r *OrdersRepository) RemoveFieldFromOrder(ctx context.Context, orderID, fieldID uint64) error {
	query, args, err := sq.Delete("field_orders").
		Where(sq.Eq{"field_id": fieldID, "order_id": orderID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrdersRepository) ListFieldsForOrder(ctx context.Context, orderID uint64) ([]uint64, error) {
	query, args, err := sq.Select("field_id").
		From("field_orders").
		Where(sq.Eq{"order_id": orderID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fieldIDs []uint64
	for rows.Next() {
		var fieldID uint64
		if err := rows.Scan(&fieldID); err != nil {
			return nil, err
		}
		fieldIDs = append(fieldIDs, fieldID)
	}

	return fieldIDs, nil
}

func (r *OrdersRepository) ActivateOrder(ctx context.Context, orderID uint64, expectedCompletion time.Time) error {
	query, args, err := sq.Insert("active_orders").
		Columns("id", "expected_completion").
		Values(orderID, expectedCompletion).
		Suffix("ON CONFLICT (id) DO UPDATE SET expected_completion = EXCLUDED.expected_completion").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	return err
}

func (r *OrdersRepository) DeactivateOrder(ctx context.Context, orderID uint64) error {
	query, args, err := sq.Delete("active_orders").
		Where(sq.Eq{"id": orderID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrdersRepository) GetActiveOrder(ctx context.Context, orderID uint64) (*models.ActiveOrder, error) {
	query, args, err := sq.Select("id", "expected_completion").
		From("active_orders").
		Where(sq.Eq{"id": orderID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var ao models.ActiveOrder
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&ao.OrderID, &ao.ExpectedCompletion)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &ao, nil
}

func (r *OrdersRepository) GetOrdersByContractorID(ctx context.Context, contractorID uint64) ([]uint64, error) {
	query, args, err := sq.Select("id").
		From("orders").
		Where(sq.Eq{"contractor_id": contractorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orderIDs []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		orderIDs = append(orderIDs, id)
	}

	return orderIDs, nil
}

func (r *OrdersRepository) GetOrdersByOperatorID(ctx context.Context, operatorID uint64) ([]*models.Order, error) {
	query, args, err := sq.Select(
		"id",
		"contractor_id",
		"type_process_id",
		"status",
		"created_at",
		"data_start",
		"data_end",
		"materials_provided",
		"manager_id",
		"operator_id",
		"order_type",
	).
		From("orders").
		Where(sq.Eq{"operator_id": operatorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var o models.Order
		var managerID sql.NullInt64
		var operatorID sql.NullInt64
		if err := rows.Scan(
			&o.ID,
			&o.ContractorID,
			&o.TypeProcessID,
			&o.Status,
			&o.CreatedAt,
			&o.StartDate,
			&o.EndDate,
			&o.MaterialsProvided,
			&managerID,
			&operatorID,
			&o.OrderType,
		); err != nil {
			return nil, err
		}

		if managerID.Valid {
			val := uint64(managerID.Int64)
			o.ManagerID = &val
		} else {
			o.ManagerID = nil
		}
		if operatorID.Valid {
			val := uint64(operatorID.Int64)
			o.OperatorID = &val
		} else {
			o.OperatorID = nil
		}

		orders = append(orders, &o)
	}

	return orders, nil
}
