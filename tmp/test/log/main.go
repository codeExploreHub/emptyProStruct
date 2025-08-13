package main

import (
	"errors"
	"fmt"
	"os"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

func initLogger() {
	cfg := Config{}
	data, err := os.ReadFile("log.yaml")
	if err != nil {
		panic(err)
	}
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}
	if err = Init(cfg); err != nil {
		panic(err)
	}
}

// 运行： cd emptyProStruct/tmp/test/log
// go run main.go logger.go
func main() {
	initLogger()
	defer L().Sync()
	fmt.Println("xxxxxx")
	Info("用户登录成功",
		zap.String("username", "john"),
		zap.Int("user_id", 123),
	)

	// 错误日志
	Error("操作失败",
		zap.String("func", "doSomething"),
		zap.Error(errors.New("xxxxxxx")),
	)
}
