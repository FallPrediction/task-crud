package domain

type Task struct {
	ID     uint64 `bun:",pk,autoincrement"`
	Name   string `bun:",notnull"`
	Status uint8  `bun:",notnull"`
}
