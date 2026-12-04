package env

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func Load() {
	if err := godotenv.Load(".env"); err != nil {
		logrus.Warn("File .env tidak ditemukan, menggunakan environment system")
	}
}

func GetString(name string) string {
	return os.Getenv(name)
}

func GetBool(name string) bool {
	v, err := strconv.ParseBool(os.Getenv(name))
	if err != nil {
		return false
	}
	return v
}

func GetInt(name string) int {
	v, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return 0
	}
	return v
}
