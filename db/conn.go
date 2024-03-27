package db

import (
	"github.com/labstack/gommon/log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func sqliteConn() *gorm.DB {
	var err error
	var db *gorm.DB
	db, err = gorm.Open(sqlite.Open("/Users/sh00110ml/GolandProjects/mockServer/test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Migrate the schema
	err = db.AutoMigrate(&HttpRequest{}, &WsMessage{})
	if err != nil {
		log.Errorf("failed to migrate: %s", err)
		panic(err)
	}
	return db
}

var Conn = sqliteConn()
