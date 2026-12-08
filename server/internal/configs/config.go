package configs

import (
	"go-iam/server/internal/static"
	"os"
	"sync"

	"go.yaml.in/yaml/v3"
)

var cfg *config
var lock sync.Mutex

type config struct {
	Server   Server   `yaml:"server"`
	Logger   Logger   `yaml:"logger"`
	Database database `yaml:"database"`
}

// GetConfig 获取配置信息
func GetConfig() *config {
	// 判断是否已经创建过 config
	// DCL 单例模式 double check lock
	if cfg != nil {
		return cfg
	}

	lock.Lock()
	defer lock.Unlock()

	if cfg != nil {
		return cfg
	}

	var _cfg *config

	configPath := os.Getenv(static.CfgPath)
	bytes, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}
	// 对文件内容进行反序列化
	err = yaml.Unmarshal(bytes, &_cfg)
	if err != nil {
		panic(err)
	}

	cfg = _cfg
	return cfg
}
