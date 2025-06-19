package db

import (
	"fmt"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"os"
)

func sqliteConn() *gorm.DB {
	var err error
	var db *gorm.DB
	pwd, _ := os.Getwd()
	//pwd := "/Users/sh00110ml/GolandProjects/mockServer"
	db, err = gorm.Open(sqlite.Open(fmt.Sprintf("%s/data/test.db", pwd)), &gorm.Config{})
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
