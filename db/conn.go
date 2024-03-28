package db

import (
	"fmt"
	"github.com/labstack/gommon/log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"os"
)

func sqliteConn() *gorm.DB {
	var err error
	var db *gorm.DB
	pwd, _ := os.Getwd()
	db, err = gorm.Open(sqlite.Open(fmt.Sprintf("%s/test.db", pwd)), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Migrate the schema
	err = db.AutoMigrate(&HttpRequest{}, &WsMessage{}, &RequestConfigBody{})
	if err != nil {
		log.Errorf("failed to migrate: %s", err)
		panic(err)
	}
	return db
}

var Conn = sqliteConn()
