package internal

import (
	"emptyProStruct/cmd/commands"
	"emptyProStruct/internal/http"
	orderhttp "emptyProStruct/internal/http/order"
	ordercontroller "emptyProStruct/internal/http/order/controllers"
	"emptyProStruct/internal/library/config"
	"emptyProStruct/internal/library/log"
	repository "emptyProStruct/internal/repository"
	"emptyProStruct/internal/repository/mysql"
	orderrepo "emptyProStruct/internal/repository/order"
	"emptyProStruct/internal/repository/redis"
	orderservice "emptyProStruct/internal/service/order/service"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/urfave/cli"
	"go.uber.org/zap"
)

type Application struct {
	*gin.Engine
	commands []cli.Command
	cfg      *config.Config
}

// Run 启动应用程序并监听在8080端口
func (app *Application) Run() {
	log.Debug("启动服务成功，监听端口:", zap.String("port", app.cfg.Server.Port))
	app.Engine.Run(app.cfg.Server.Host + ":" + app.cfg.Server.Port)
}

// RunCli 启动命令行应用程序
// 使用 cli 包创建一个新的应用程序实例，并设置其名称和命令
// 如果运行应用程序时出现错误，则记录错误信息
func (app *Application) RunCli() {
	appCli := cli.NewApp()
	appCli.Name = "emptyProStruct" // 默认程序名是当前目录下的可执行文件名
	appCli.Commands = app.commands
	if err := appCli.Run(os.Args); err != nil {
		log.Info("启动服务失败，err:", zap.Any("error-type", err))
	}
}

// Create 函数用于初始化应用程序
//
// 参数：
// app *Application: 指向Application类型的指针，用于存储应用程序的配置和引擎等信息
func Create(app *Application) {
	dBconfig := "./conf/db/dbconfig.yaml"
	redisConfig := "./conf/db/redis.yaml"
	apptoml := "./conf/app.toml"
	config.LoadConfig(apptoml, &config.Conf)
	// 记录配置信息
	app.cfg = &config.Conf
	basicDB, err := mysql.NewBasicDB(dBconfig)
	if err != nil {
		panic(err)
	}
	redis, err := redis.NewRedis(redisConfig)
	if err != nil {
		panic(err)
	}
	log.Init(config.Conf.Log) // 日志配置在 app toml 中
	repo := repository.NewRepository(basicDB, redis)
	txManager := repository.NewGromTransaction(basicDB)
	orderRepository := orderrepo.NewOrderRepository(repo)
	orderService := orderservice.NewOrderService(orderRepository, txManager)
	orderServiceScript := orderservice.NewOrderServiceScript(orderRepository, txManager)
	orderController := ordercontroller.NewOrderController(orderService)
	orderRouter := orderhttp.NewHTTPRouter(orderController)

	app.Engine = http.InitRouter(orderRouter)
	app.commands = commands.InitCommand(orderServiceScript)
}
