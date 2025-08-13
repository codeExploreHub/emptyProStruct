package main

import (
	"emptyProStruct/internal"
)

// main 函数是程序的入口点。
// 它会创建一个 internal.Application 实例，
// 调用 internal.Create 函数初始化该实例，
// 最后调用实例的 RunCli 方法运行命令行接口。
func main() {
	app := &internal.Application{}
	internal.Create(app)
	app.RunCli()
}
