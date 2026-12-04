package migration

import (
	"POJ-backend-test/model/entity"
	"POJ-backend-test/pkg/constant"
	dbDriver "POJ-backend-test/pkg/db"
	"POJ-backend-test/pkg/util/env"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Migration interface {
	AutoMigrate() error
	SetDb(*gorm.DB)
}

type migration struct {
	Db            *gorm.DB
	DbModels      []interface{}
	IsAutoMigrate bool
}

func Init() {
	if !env.GetBool(constant.MIGRATION_ENABLED) {
		return
	}

	mgConfigurations := map[string]Migration{
		constant.DB_POJ: &migration{
			DbModels: []interface{}{
				&entity.User{},
				&entity.Todo{},
			},
			IsAutoMigrate: true,
		},
	}

	for k, v := range mgConfigurations {
		conn, err := dbDriver.GetConnection(k)
		if err != nil {
			logrus.Error("Failed to run migration, database not found ", k)
			continue
		}
		v.SetDb(conn)
		if err := v.AutoMigrate(); err != nil {
			logrus.Error("Failed to run migration: ", err)
			continue
		}
		logrus.Info("Successfully run migration for database ", k)
	}
}

func (m *migration) AutoMigrate() error {
	if !m.IsAutoMigrate {
		return nil
	}
	return m.Db.AutoMigrate(m.DbModels...)
}

func (m *migration) SetDb(db *gorm.DB) {
	m.Db = db
}
