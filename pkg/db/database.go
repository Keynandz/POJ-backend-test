package db

import (
	"errors"
	"fmt"

	"POJ-backend-test/pkg/constant"
	"POJ-backend-test/pkg/util/env"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var dbConnections map[string]*gorm.DB

func Init() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		env.GetString(constant.DB_HOST),
		env.GetString(constant.DB_USER),
		env.GetString(constant.DB_PASS),
		env.GetString(constant.DB_NAME),
		env.GetString(constant.DB_PORT),
		env.GetString(constant.DB_SSLMODE),
		env.GetString(constant.DB_TZ),
	)

	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database %s: %v", constant.DB_POJ, err))
	}

	dbConnections = map[string]*gorm.DB{
		constant.DB_POJ: conn,
	}
	logrus.Info("Successfully connected to database ", constant.DB_POJ)
}

func GetConnection(name string) (*gorm.DB, error) {
	if dbConnections[name] == nil {
		return nil, errors.New("connection is undefined")
	}
	return dbConnections[name], nil
}
