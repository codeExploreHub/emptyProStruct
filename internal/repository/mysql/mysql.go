package mysql

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type (
	BasicDB struct {
		*gorm.DB
	}
)

// DBConfig 定义数据库配置结构
type DBConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Charset  string `yaml:"charset"`
}

// NewBasicDB 从配置文件创建数据库连接
func NewBasicDB(configPath string) (*BasicDB, error) {

	// 读取配置文件
	config, err := loadDBConfig(configPath)
	if err != nil {
		return nil, err
	}

	// 构建DSN
	dsn := config.User + ":" + config.Password + "@tcp(" + config.Host + ":" + config.Port + ")/" +
		config.Database + "?charset=" + config.Charset + "&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &BasicDB{db}, nil
}

// loadDBConfig 从YAML文件加载数据库配置
func loadDBConfig(path string) (*DBConfig, error) {
	// absPath, err := filepath.Abs("./conf/db")
	// if err != nil {
	// 	fmt.Println("获取绝对路径失败:", err)
	// 	return nil, err
	// }
	// fmt.Println("配置文件路径:", absPath)
	// path = filepath.Join(absPath, path)
	fmt.Println("配置文件路径:", path)
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config DBConfig
	err = yaml.Unmarshal(file, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
