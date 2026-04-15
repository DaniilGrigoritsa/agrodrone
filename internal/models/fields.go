package models

type Field struct {
	ID              uint64 `db:"id"`
	UserID          uint64 `db:"user_id"`
	CadastralNumber string `db:"cadastral_number"`
	MapFile         []byte `db:"map_file"`
}
