package models

import "time"

type Material struct {
	ID        uint64
	UserID    uint64
	Type      string
	Name      string
	Amount    uint64
	Status    string
	CreatedAt time.Time
}

type SelectedMaterial struct {
	ID         uint64
	OrderID    uint64
	MaterialID uint64
	Amount     uint64
}
