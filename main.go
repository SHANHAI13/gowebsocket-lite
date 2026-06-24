// Package main WebSocket 聊天系统 (精简版)
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"

	"gowebsocket-lite/routers"
	"gowebsocket-lite/servers/websocket"
)

func main() {
	initConfig()
	initFile()

	router := gin.Default()

	// 初始化路由
	routers.Init(router)
	routers.WebsocketInit()

	// 启动 WebSocket 服务
	go websocket.StartWebSocket()

	// 启动 HTTP 服务
	httpPort := viper.GetString("app.httpPort")
	fmt.Println("服务启动成功，访问 http://127.0.0.1:" + httpPort + "/home/index")
	_ = http.ListenAndServe(":"+httpPort, router)
}

func initConfig() {
	viper.SetConfigName("config/app")
	viper.AddConfigPath(".")
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	fmt.Println("config app:", viper.Get("app"))
}

func initFile() {
	gin.DisableConsoleColor()

	logFile := viper.GetString("app.logFile")
	f, _ := os.Create(logFile)
	gin.DefaultWriter = io.MultiWriter(f)
}
