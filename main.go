package main

import (
	"github.com/FallPrediction/task-crud/internal"
)

func main() {
	db := internal.NewDB()
	router := internal.NewRouter(db)
	router.Run()
}
