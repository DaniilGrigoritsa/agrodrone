package models

import "time"

type Order struct {
	ID                uint64
	ContractorID      uint64
	TypeProcessID     uint64
	Status            string
	StartDate         time.Time
	EndDate           time.Time
	CreatedAt         time.Time
	ManagerID         *uint64
	OperatorID        *uint64
	MaterialsProvided bool
	OrderType         string
}

type FieldOrder struct {
	FieldID uint64
	OrderID uint64
}

type ActiveOrder struct {
	OrderID            uint64
	ExpectedCompletion time.Time
}
