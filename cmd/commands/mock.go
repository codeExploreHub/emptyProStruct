package commands

import (
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/urfave/cli"
)

var Mock cli.Command

type mock struct {
}

// init 初始化mock命令
func init() {
	var x = new(mock)
	subCommand := []cli.Command{}

	subCommand = append(subCommand, cli.Command{
		Name:   "order",
		Usage:  "order mock server",
		Action: x.orderMockService,
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:  "port",
				Usage: "order server port",
				Value: "8081",
			},
		},
	})

	Mock = cli.Command{
		Name:        "mock",
		Usage:       "mock order server",
		Subcommands: subCommand,
	}
}

func (m *mock) orderMockService(ctx *cli.Context) error {
	port := ctx.String("port")
	r := gin.Default()
	errMsg := `
		{
			"msg": "error message",
			"code": 500
		}
		`
	// 设置一个全集中间件，处理完前面的请求之后，随机报错
	r.Use(gin.HandlerFunc(func(ctx *gin.Context) {
		ctx.Next()
		//  取出响应结果
		msg := ctx.GetString("msg")
		if rand.Intn(5) == 1 {
			msg = errMsg
		}
		ctx.Data(http.StatusOK, "application/json; charset=utf-8", []byte(msg))
	}))

	orderGroup := r.Group("order")
	orderGroup.Any("/list", func(ctx *gin.Context) {
		msg := `
			{
				"total": 10,
				"list": [
					{
						"id": 1,
						"name": "order_001",
						"status": 1
					}
				]
			}`
		ctx.Set("msg", msg)
	})
	r.Run(":" + port)
	return nil
}
