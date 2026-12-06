package internal

import (
	"context"
	"database/sql"

	"github.com/FallPrediction/task-crud/internal/domain"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite"
)

func NewDB() *bun.DB {
	sqldb, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		panic(err)
	}

	sqldb.SetMaxOpenConns(1)

	db := bun.NewDB(sqldb, sqlitedialect.New())
	_, err = db.NewCreateTable().
		Model((*domain.Task)(nil)).
		IfNotExists().
		Exec(context.Background())
	if err != nil {
		panic(err)
	}

	return db
}
