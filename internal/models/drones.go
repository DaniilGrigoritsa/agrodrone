package models

import "time"

type Drone struct {
	ID                   uint64
	UserID               uint64
	Name                 string
	BatteryChargeTime    float64
	FlightTime           float64
	MaxWindSpeed         float64
	MaxFlightSpeed       float64
	MaxWorkingSpeed      float64
	SprayingParams       *DroneSprayingParams
	SpreadingParams      *DroneSpreadingParams
	Weight               float64
	LiftCapacity         float64
	Width                float64
	Height               float64
	OperatingTemperature float64
	MaxFlightHeight      float64
	RotationSpeed        float64
	ImageKey             string
	Quantity             uint64
}

type DroneSprayingParams struct {
	ID       uint64
	FlowRate float64
	Capacity float64
	Width    float64
}

type DroneSpreadingParams struct {
	ID       uint64
	FlowRate float64
	Capacity float64
	Width    float64
}

type SelectedDrone struct {
	ID        uint64
	DroneID   uint64
	OrderID   uint64
	StartDate time.Time
	EndDate   *time.Time
	Quantity  uint64
}

type RecommendedDrone struct {
	TypeID  uint64
	DroneID uint64
}
