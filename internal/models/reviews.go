package models

type Review struct {
	ID       uint64
	UserID   uint64
	UserName string
	Text     string
}
