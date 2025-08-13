package main

import (
	"emptyProStruct/internal"
)

// main 函数是程序的入口点。
//
// 它首先创建一个 internal 包中的 Application 类型的实例，
// 然后调用 internal 包中的 Create 函数来初始化这个实例，
// 最后调用该实例的 Run 方法来运行应用程序。
func main() {
	app := &internal.Application{}
	internal.Create(app)
	app.Run()
}
