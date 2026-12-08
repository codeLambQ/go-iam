package configs

import (
	"errors"
	"fmt"
	"strings"
)

var mysqlDsn = "%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local"
var postresqlDsn = "host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai"

var dsnMap = map[string]func(db *database) string{
	"mysql": func(db *database) string {
		return fmt.Sprintf(mysqlDsn, db.Username, db.Password, db.Hosts, db.Port, db.DBname)
	},
	"postgresql": func(db *database) string {
		return fmt.Sprintf(postresqlDsn, db.Hosts, db.Username, db.Password, db.DBname, db.Port)
	},
}

type database struct {
	Driver   string `yaml:"driver"`
	Hosts    string `yaml:"hosts"`
	Port     int    `yaml:"port"`
	DBname   string `yaml:"dbname"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

func (db *database) GetDsh() (string, error) {
	if len(strings.Trim(db.Driver, " ")) <= 0 {
		return "", errors.New("检查 driver 配置是否一致")
	}
	if dsn, ok := dsnMap[db.Driver]; ok {
		return dsn(db), nil
	}

	return "", fmt.Errorf("%s 该数据库暂不支持\r\n", db.Driver)
}
