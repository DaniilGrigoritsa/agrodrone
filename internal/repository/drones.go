package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"database/sql"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type DronesRepository struct {
	db *database.Database
}

func NewDronesReposiroty(db *database.Database) *DronesRepository {
	return &DronesRepository{
		db: db,
	}
}

func (r *DronesRepository) CreateDrone(ctx context.Context, drone *models.Drone) (*models.Drone, error) {
	query, args, err := sq.Insert("drones").
		Columns(
			"user_id",
			"drone_name",
			"battery_charge_time",
			"flight_time",
			"max_wind_speed",
			"max_flight_speed",
			"max_working_speed",
			"weight",
			"lift_capacity",
			"width",
			"height",
			"operating_temperature",
			"max_flight_height",
			"rotation_speed",
			"quantity",
		).
		Values(
			drone.UserID,
			drone.Name,
			drone.BatteryChargeTime,
			drone.FlightTime,
			drone.MaxWindSpeed,
			drone.MaxFlightSpeed,
			drone.MaxWorkingSpeed,
			drone.Weight,
			drone.LiftCapacity,
			drone.Width,
			drone.Height,
			drone.OperatingTemperature,
			drone.MaxFlightHeight,
			drone.RotationSpeed,
			drone.Quantity,
		).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&drone.ID)
	if err != nil {
		return nil, err
	}

	if drone.SprayingParams != nil {
		spQuery, spArgs, err := sq.Insert("drones_spraying_params").
			Columns("drone_id", "flow_rate", "capacity", "width").
			Values(drone.ID, drone.SprayingParams.FlowRate, drone.SprayingParams.Capacity, drone.SprayingParams.Width).
			Suffix("RETURNING id").
			PlaceholderFormat(sq.Dollar).
			ToSql()
		if err != nil {
			return nil, err
		}

		err = r.db.Pool.QueryRow(ctx, spQuery, spArgs...).Scan(&drone.SprayingParams.ID)
		if err != nil {
			return nil, err
		}
	}

	if drone.SpreadingParams != nil {
		spdQuery, spdArgs, err := sq.Insert("drones_spreading_params").
			Columns("drone_id", "flow_rate", "capacity", "width").
			Values(drone.ID, drone.SpreadingParams.FlowRate, drone.SpreadingParams.Capacity, drone.SpreadingParams.Width).
			Suffix("RETURNING id").
			PlaceholderFormat(sq.Dollar).
			ToSql()
		if err != nil {
			return nil, err
		}

		err = r.db.Pool.QueryRow(ctx, spdQuery, spdArgs...).Scan(&drone.SpreadingParams.ID)
		if err != nil {
			return nil, err
		}
	}

	return drone, nil
}

func (r *DronesRepository) GetDroneByID(ctx context.Context, id uint64) (*models.Drone, error) {
	query, args, err := sq.Select(
		"d.id",
		"d.user_id",
		"d.drone_name",
		"d.battery_charge_time",
		"d.flight_time",
		"d.max_wind_speed",
		"d.max_flight_speed",
		"d.max_working_speed",
		"d.image_key",
		"sp.id",
		"sp.flow_rate",
		"sp.capacity",
		"sp.width",
		"spd.id",
		"spd.flow_rate",
		"spd.capacity",
		"spd.width",
		"d.weight",
		"d.lift_capacity",
		"d.width",
		"d.height",
		"d.operating_temperature",
		"d.max_flight_height",
		"d.rotation_speed",
		"d.quantity",
	).
		From("drones d").
		LeftJoin("drones_spraying_params sp ON sp.drone_id = d.id").
		LeftJoin("drones_spreading_params spd ON spd.drone_id = d.id").
		Where(sq.Eq{"d.id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var drone models.Drone
	var userID sql.NullInt64
	var imageKey sql.NullString
	var sprayingParamsID, spreadingParamsID *uint64
	var sprayingFlowRate, sprayingCapacity, sprayingWidth sql.NullFloat64
	var spreadingFlowRate, spreadingCapacity, spreadingWidth sql.NullFloat64

	err = row.Scan(
		&drone.ID,
		&userID,
		&drone.Name,
		&drone.BatteryChargeTime,
		&drone.FlightTime,
		&drone.MaxWindSpeed,
		&drone.MaxFlightSpeed,
		&drone.MaxWorkingSpeed,
		&imageKey,
		&sprayingParamsID,
		&sprayingFlowRate,
		&sprayingCapacity,
		&sprayingWidth,
		&spreadingParamsID,
		&spreadingFlowRate,
		&spreadingCapacity,
		&spreadingWidth,
		&drone.Weight,
		&drone.LiftCapacity,
		&drone.Width,
		&drone.Height,
		&drone.OperatingTemperature,
		&drone.MaxFlightHeight,
		&drone.RotationSpeed,
		&drone.Quantity,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if userID.Valid {
		drone.UserID = uint64(userID.Int64)
	}
	if imageKey.Valid {
		drone.ImageKey = imageKey.String
	}

	if sprayingParamsID != nil {
		drone.SprayingParams = &models.DroneSprayingParams{
			ID:       *sprayingParamsID,
			FlowRate: sprayingFlowRate.Float64,
			Capacity: sprayingCapacity.Float64,
			Width:    sprayingWidth.Float64,
		}
	}

	if spreadingParamsID != nil {
		drone.SpreadingParams = &models.DroneSpreadingParams{
			ID:       *spreadingParamsID,
			FlowRate: spreadingFlowRate.Float64,
			Capacity: spreadingCapacity.Float64,
			Width:    spreadingWidth.Float64,
		}
	}

	return &drone, nil
}

func (r *DronesRepository) UpdateDrone(ctx context.Context, drone *models.Drone) (*models.Drone, error) {
	query, args, err := sq.Update("drones").
		Set("drone_name", drone.Name).
		Set("battery_charge_time", drone.BatteryChargeTime).
		Set("flight_time", drone.FlightTime).
		Set("max_wind_speed", drone.MaxWindSpeed).
		Set("max_flight_speed", drone.MaxFlightSpeed).
		Set("max_working_speed", drone.MaxWorkingSpeed).
		Set("weight", drone.Weight).
		Set("lift_capacity", drone.LiftCapacity).
		Set("width", drone.Width).
		Set("height", drone.Height).
		Set("operating_temperature", drone.OperatingTemperature).
		Set("max_flight_height", drone.MaxFlightHeight).
		Set("rotation_speed", drone.RotationSpeed).
		Where(sq.Eq{"id": drone.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if drone.SprayingParams != nil {
		var existingID int
		err := r.db.Pool.QueryRow(ctx,
			"SELECT id FROM drones_spraying_params WHERE drone_id = $1", drone.ID,
		).Scan(&existingID)

		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}

		if existingID > 0 {
			_, err = r.db.Pool.Exec(ctx,
				`UPDATE drones_spraying_params SET flow_rate=$1, capacity=$2, width=$3 WHERE id=$4`,
				drone.SprayingParams.FlowRate,
				drone.SprayingParams.Capacity,
				drone.SprayingParams.Width,
				existingID,
			)
			if err != nil {
				return nil, err
			}
			drone.SprayingParams.ID = uint64(existingID)
		} else {
			err = r.db.Pool.QueryRow(ctx,
				`INSERT INTO drones_spraying_params (drone_id, flow_rate, capacity, width)
				VALUES ($1,$2,$3,$4) RETURNING id`,
				drone.ID,
				drone.SprayingParams.FlowRate,
				drone.SprayingParams.Capacity,
				drone.SprayingParams.Width,
			).Scan(&drone.SprayingParams.ID)
			if err != nil {
				return nil, err
			}
		}
	}

	if drone.SpreadingParams != nil {
		var existingID int
		err := r.db.Pool.QueryRow(ctx,
			"SELECT id FROM drones_spreading_params WHERE drone_id = $1", drone.ID,
		).Scan(&existingID)

		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}

		if existingID > 0 {
			_, err = r.db.Pool.Exec(ctx,
				`UPDATE drones_spreading_params SET flow_rate=$1, capacity=$2, width=$3 WHERE id=$4`,
				drone.SpreadingParams.FlowRate,
				drone.SpreadingParams.Capacity,
				drone.SpreadingParams.Width,
				existingID,
			)
			if err != nil {
				return nil, err
			}
			drone.SpreadingParams.ID = uint64(existingID)
		} else {
			err = r.db.Pool.QueryRow(ctx,
				`INSERT INTO drones_spreading_params (drone_id, flow_rate, capacity, width)
				VALUES ($1,$2,$3,$4) RETURNING id`,
				drone.ID,
				drone.SpreadingParams.FlowRate,
				drone.SpreadingParams.Capacity,
				drone.SpreadingParams.Width,
			).Scan(&drone.SpreadingParams.ID)
			if err != nil {
				return nil, err
			}
		}
	}

	return drone, nil
}

func (r *DronesRepository) UpdateDroneQuantity(ctx context.Context, droneID, quantity int32) error {
	query, args, err := sq.Update("drones").
		Set("quantity", quantity).
		Where(sq.Eq{"id": droneID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *DronesRepository) DeleteDroneByID(ctx context.Context, id uint64) error {
	query, args, err := sq.Delete("drones").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *DronesRepository) ListDrones(ctx context.Context, limit, offset uint64) ([]*models.Drone, error) {
	query, args, err := sq.Select(
		"d.id",
		"d.user_id",
		"d.drone_name",
		"d.battery_charge_time",
		"d.flight_time",
		"d.max_wind_speed",
		"d.max_flight_speed",
		"d.max_working_speed",
		"d.image_key",
		"sp.id",
		"sp.flow_rate",
		"sp.capacity",
		"sp.width",
		"spd.id",
		"spd.flow_rate",
		"spd.capacity",
		"spd.width",
		"d.weight",
		"d.lift_capacity",
		"d.width",
		"d.height",
		"d.operating_temperature",
		"d.max_flight_height",
		"d.rotation_speed",
		"d.quantity",
	).
		From("drones d").
		LeftJoin("drones_spraying_params sp ON sp.drone_id = d.id").
		LeftJoin("drones_spreading_params spd ON spd.drone_id = d.id").
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	defer rows.Close()

	var drones []*models.Drone
	for rows.Next() {
		var drone models.Drone
		var userID sql.NullInt64
		var imageKey sql.NullString
		var sprayingParamsID, spreadingParamsID *uint64
		var sprayingFlowRate, sprayingCapacity, sprayingWidth sql.NullFloat64
		var spreadingFlowRate, spreadingCapacity, spreadingWidth sql.NullFloat64

		err = rows.Scan(
			&drone.ID,
			&userID,
			&drone.Name,
			&drone.BatteryChargeTime,
			&drone.FlightTime,
			&drone.MaxWindSpeed,
			&drone.MaxFlightSpeed,
			&drone.MaxWorkingSpeed,
			&imageKey,
			&sprayingParamsID,
			&sprayingFlowRate,
			&sprayingCapacity,
			&sprayingWidth,
			&spreadingParamsID,
			&spreadingFlowRate,
			&spreadingCapacity,
			&spreadingWidth,
			&drone.Weight,
			&drone.LiftCapacity,
			&drone.Width,
			&drone.Height,
			&drone.OperatingTemperature,
			&drone.MaxFlightHeight,
			&drone.RotationSpeed,
			&drone.Quantity,
		)
		if err != nil {
			return nil, err
		}

		if userID.Valid {
			drone.UserID = uint64(userID.Int64)
		}
		if imageKey.Valid {
			drone.ImageKey = imageKey.String
		}

		if sprayingParamsID != nil {
			drone.SprayingParams = &models.DroneSprayingParams{
				ID:       *sprayingParamsID,
				FlowRate: sprayingFlowRate.Float64,
				Capacity: sprayingCapacity.Float64,
				Width:    sprayingWidth.Float64,
			}
		}

		if spreadingParamsID != nil {
			drone.SpreadingParams = &models.DroneSpreadingParams{
				ID:       *spreadingParamsID,
				FlowRate: spreadingFlowRate.Float64,
				Capacity: spreadingCapacity.Float64,
				Width:    spreadingWidth.Float64,
			}
		}

		drones = append(drones, &drone)
	}

	return drones, nil
}

func (r *DronesRepository) GetDronesByUserId(ctx context.Context, userID uint64) ([]*models.Drone, error) {
	query, args, err := sq.Select(
		"d.id",
		"d.user_id",
		"d.drone_name",
		"d.battery_charge_time",
		"d.flight_time",
		"d.max_wind_speed",
		"d.max_flight_speed",
		"d.max_working_speed",
		"d.image_key",
		"sp.id",
		"sp.flow_rate",
		"sp.capacity",
		"sp.width",
		"spd.id",
		"spd.flow_rate",
		"spd.capacity",
		"spd.width",
		"d.weight",
		"d.lift_capacity",
		"d.width",
		"d.height",
		"d.operating_temperature",
		"d.max_flight_height",
		"d.rotation_speed",
		"d.quantity",
	).
		From("drones d").
		LeftJoin("drones_spraying_params sp ON sp.drone_id = d.id").
		LeftJoin("drones_spreading_params spd ON spd.drone_id = d.id").
		Where(sq.Eq{"d.user_id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	defer rows.Close()

	var drones []*models.Drone
	for rows.Next() {
		var drone models.Drone
		var userID sql.NullInt64
		var imageKey sql.NullString
		var sprayingParamsID, spreadingParamsID *uint64
		var sprayingFlowRate, sprayingCapacity, sprayingWidth sql.NullFloat64
		var spreadingFlowRate, spreadingCapacity, spreadingWidth sql.NullFloat64

		err = rows.Scan(
			&drone.ID,
			&userID,
			&drone.Name,
			&drone.BatteryChargeTime,
			&drone.FlightTime,
			&drone.MaxWindSpeed,
			&drone.MaxFlightSpeed,
			&drone.MaxWorkingSpeed,
			&imageKey,
			&sprayingParamsID,
			&sprayingFlowRate,
			&sprayingCapacity,
			&sprayingWidth,
			&spreadingParamsID,
			&spreadingFlowRate,
			&spreadingCapacity,
			&spreadingWidth,
			&drone.Weight,
			&drone.LiftCapacity,
			&drone.Width,
			&drone.Height,
			&drone.OperatingTemperature,
			&drone.MaxFlightHeight,
			&drone.RotationSpeed,
			&drone.Quantity,
		)
		if err != nil {
			return nil, err
		}

		if userID.Valid {
			drone.UserID = uint64(userID.Int64)
		}
		if imageKey.Valid {
			drone.ImageKey = imageKey.String
		}

		if sprayingParamsID != nil {
			drone.SprayingParams = &models.DroneSprayingParams{
				ID:       *sprayingParamsID,
				FlowRate: sprayingFlowRate.Float64,
				Capacity: sprayingCapacity.Float64,
				Width:    sprayingWidth.Float64,
			}
		}

		if spreadingParamsID != nil {
			drone.SpreadingParams = &models.DroneSpreadingParams{
				ID:       *spreadingParamsID,
				FlowRate: spreadingFlowRate.Float64,
				Capacity: spreadingCapacity.Float64,
				Width:    spreadingWidth.Float64,
			}
		}

		drones = append(drones, &drone)
	}

	return drones, nil
}

func (r *DronesRepository) GetDronesByIds(ctx context.Context, droneIDs []uint64) ([]*models.Drone, error) {
	if len(droneIDs) == 0 {
		return []*models.Drone{}, nil
	}

	idInterfaces := make([]interface{}, len(droneIDs))
	for i, id := range droneIDs {
		idInterfaces[i] = id
	}

	queryBuilder := sq.Select(
		"d.id",
		"d.user_id",
		"d.drone_name",
		"d.battery_charge_time",
		"d.flight_time",
		"d.max_wind_speed",
		"d.max_flight_speed",
		"d.max_working_speed",
		"d.image_key",
		"sp.id",
		"sp.flow_rate",
		"sp.capacity",
		"sp.width",
		"spd.id",
		"spd.flow_rate",
		"spd.capacity",
		"spd.width",
		"d.weight",
		"d.lift_capacity",
		"d.width",
		"d.height",
		"d.operating_temperature",
		"d.max_flight_height",
		"d.rotation_speed",
		"d.quantity",
	).
		From("drones d").
		LeftJoin("drones_spraying_params sp ON sp.drone_id = d.id").
		LeftJoin("drones_spreading_params spd ON spd.drone_id = d.id").
		Where(sq.Eq{"d.id": idInterfaces})

	query, args, err := queryBuilder.
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	defer rows.Close()

	var drones []*models.Drone
	for rows.Next() {
		var drone models.Drone
		var userID sql.NullInt64
		var imageKey sql.NullString
		var sprayingParamsID, spreadingParamsID *uint64
		var sprayingFlowRate, sprayingCapacity, sprayingWidth sql.NullFloat64
		var spreadingFlowRate, spreadingCapacity, spreadingWidth sql.NullFloat64

		err = rows.Scan(
			&drone.ID,
			&userID,
			&drone.Name,
			&drone.BatteryChargeTime,
			&drone.FlightTime,
			&drone.MaxWindSpeed,
			&drone.MaxFlightSpeed,
			&drone.MaxWorkingSpeed,
			&imageKey,
			&sprayingParamsID,
			&sprayingFlowRate,
			&sprayingCapacity,
			&sprayingWidth,
			&spreadingParamsID,
			&spreadingFlowRate,
			&spreadingCapacity,
			&spreadingWidth,
			&drone.Weight,
			&drone.LiftCapacity,
			&drone.Width,
			&drone.Height,
			&drone.OperatingTemperature,
			&drone.MaxFlightHeight,
			&drone.RotationSpeed,
			&drone.Quantity,
		)
		if err != nil {
			return nil, err
		}

		if userID.Valid {
			drone.UserID = uint64(userID.Int64)
		}
		if imageKey.Valid {
			drone.ImageKey = imageKey.String
		}

		if sprayingParamsID != nil {
			drone.SprayingParams = &models.DroneSprayingParams{
				ID:       *sprayingParamsID,
				FlowRate: sprayingFlowRate.Float64,
				Capacity: sprayingCapacity.Float64,
				Width:    sprayingWidth.Float64,
			}
		}

		if spreadingParamsID != nil {
			drone.SpreadingParams = &models.DroneSpreadingParams{
				ID:       *spreadingParamsID,
				FlowRate: spreadingFlowRate.Float64,
				Capacity: spreadingCapacity.Float64,
				Width:    spreadingWidth.Float64,
			}
		}

		drones = append(drones, &drone)
	}

	return drones, nil
}

func (r *DronesRepository) SelectDrone(ctx context.Context, sd *models.SelectedDrone) (*models.SelectedDrone, error) {
	query, args, err := sq.Insert("selected_drones").
		Columns("drone_id", "order_id", "start_date", "end_date", "quantity").
		Values(sd.DroneID, sd.OrderID, sd.StartDate, sd.EndDate, sd.Quantity).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&sd.ID)
	if err != nil {
		return nil, err
	}

	return sd, nil
}

func (r *DronesRepository) UpdateSelectedDroneQuantity(ctx context.Context, id, quantity int32) error {
	query, args, err := sq.Update("selected_drones").
		Set("quantity", quantity).
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

func (r *DronesRepository) DeleteSelectedDrone(ctx context.Context, id int32) error {
	query, args, err := sq.Delete("selected_drones").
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

func (r *DronesRepository) ListSelectedDrones(ctx context.Context, orderID int32) ([]*models.SelectedDrone, error) {
	query, args, err := sq.Select(
		"id",
		"drone_id",
		"order_id",
		"start_date",
		"end_date",
		"quantity",
	).
		From("selected_drones").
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

	var selectedDrones []*models.SelectedDrone
	for rows.Next() {
		var sd models.SelectedDrone
		err := rows.Scan(
			&sd.ID,
			&sd.DroneID,
			&sd.OrderID,
			&sd.StartDate,
			&sd.EndDate,
			&sd.Quantity,
		)
		if err != nil {
			return nil, err
		}
		selectedDrones = append(selectedDrones, &sd)
	}

	return selectedDrones, nil
}

func (r *DronesRepository) GetSelectedDroneByID(ctx context.Context, id int32) (*models.SelectedDrone, error) {
	query, args, err := sq.
		Select("id", "drone_id", "order_id", "start_date", "end_date", "quantity").
		From("selected_drones").
		Where(sq.Eq{"id": id}).
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var sd models.SelectedDrone
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&sd.ID,
		&sd.DroneID,
		&sd.OrderID,
		&sd.StartDate,
		&sd.EndDate,
		&sd.Quantity,
	)
	if err != nil {
		return nil, err
	}

	return &sd, nil
}

func (r *DronesRepository) GetTotalSelectedQuantityByDroneID(ctx context.Context, droneID int32) (int32, error) {
	query, args, err := sq.
		Select("COALESCE(SUM(quantity), 0)").
		From("selected_drones").
		Where(sq.Eq{"drone_id": droneID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	var totalQuantity int32
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&totalQuantity)
	if err != nil {
		return 0, err
	}

	return totalQuantity, nil
}

func (r *DronesRepository) AddRecommendedDrone(ctx context.Context, typeID, droneID int32) error {
	query, args, err := sq.Insert("recommended_drones_process").
		Columns("type_id", "drone_id").
		Values(typeID, droneID).
		Suffix("ON CONFLICT DO NOTHING").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	return err
}

func (r *DronesRepository) RemoveRecommendedDrone(ctx context.Context, typeID, droneID int32) error {
	query, args, err := sq.Delete("recommended_drones_process").
		Where(sq.Eq{"type_id": typeID, "drone_id": droneID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	return err
}

func (r *DronesRepository) ListRecommendedDrones(ctx context.Context, typeID int32) ([]*models.RecommendedDrone, error) {
	query, args, err := sq.Select("type_id", "drone_id").
		From("recommended_drones_process").
		Where(sq.Eq{"type_id": typeID}).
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

	var drones []*models.RecommendedDrone
	for rows.Next() {
		var rd models.RecommendedDrone
		if err := rows.Scan(&rd.TypeID, &rd.DroneID); err != nil {
			return nil, err
		}
		drones = append(drones, &rd)
	}

	return drones, nil
}

func (r *DronesRepository) SetDroneImageKey(ctx context.Context, droneID int32, imageKey string) error {
	query, args, err := sq.Update("drones").
		Set("image_key", imageKey).
		Where(sq.Eq{"id": droneID}).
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
