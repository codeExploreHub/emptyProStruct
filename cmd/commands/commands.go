package commands

import (
	"emptyProStruct/internal/service/order/service"

	"github.com/urfave/cli"
)

// InitCommand 初始化命令函数
//
// 参数:
//
//	orderService service.OrderServiceScript: 订单服务脚本接口
//
// 返回值:
//
//	[]cli.Command: 初始化后的命令列表
func InitCommand(
	orderService service.OrderServiceScript,
) []cli.Command {
	cmds := []cli.Command{}

	cmds = append(cmds,
		cli.Command{
			Name:   "cancelOrder",
			Usage:  "取消订单",
			Action: orderService.CancelOrder,
		},
	)
	return []cli.Command{
		Mock,
		cli.Command{
			Name:        "order",
			Usage:       "订单相关",
			Subcommands: cmds,
		},
	}
}
