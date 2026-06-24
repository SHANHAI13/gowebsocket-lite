package user

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"gowebsocket-lite/common"
	"gowebsocket-lite/controllers"
	"gowebsocket-lite/models"
	"gowebsocket-lite/servers/websocket"
)

// List 查看全部在线用户
func List(c *gin.Context) {
	appIDStr := c.Query("appID")
	appIDUint64, _ := strconv.ParseInt(appIDStr, 10, 32)
	appID := uint32(appIDUint64)
	fmt.Println("http_request 查看全部在线用户", appID)
	data := make(map[string]interface{})
	userList := websocket.GetUserList(appID)
	data["userList"] = userList
	data["userCount"] = len(userList)
	controllers.Response(c, common.OK, "", data)
}

// Online 查看用户是否在线
func Online(c *gin.Context) {
	userID := c.Query("userID")
	appIDStr := c.Query("appID")
	appIDUint64, _ := strconv.ParseInt(appIDStr, 10, 32)
	appID := uint32(appIDUint64)
	fmt.Println("http_request 查看用户是否在线", userID, appIDStr)
	data := make(map[string]interface{})
	client := websocket.GetUserClient(appID, userID)
	online := client != nil && client.IsLogin()
	data["userID"] = userID
	data["online"] = online
	controllers.Response(c, common.OK, "", data)
}

// SendMessage 给用户发送消息
func SendMessage(c *gin.Context) {
	appIDStr := c.PostForm("appID")
	userID := c.PostForm("userID")
	msgID := c.PostForm("msgID")
	message := c.PostForm("message")
	appIDUint64, _ := strconv.ParseInt(appIDStr, 10, 32)
	appID := uint32(appIDUint64)
	fmt.Println("http_request 给用户发送消息", appIDStr, userID, msgID, message)

	data := make(map[string]interface{})
	client := websocket.GetUserClient(appID, userID)
	if client != nil {
		msgData := models.GetTextMsgData(userID, msgID, message)
		client.SendMsg([]byte(msgData))
		data["sendResults"] = true
	} else {
		data["sendResults"] = false
	}
	controllers.Response(c, common.OK, "", data)
}

// SendMessageAll 给全员发送消息
func SendMessageAll(c *gin.Context) {
	appIDStr := c.PostForm("appID")
	userID := c.PostForm("userID")
	msgID := c.PostForm("msgID")
	message := c.PostForm("message")
	appIDUint64, _ := strconv.ParseInt(appIDStr, 10, 32)
	appID := uint32(appIDUint64)
	fmt.Println("http_request 给全体用户发送消息", appIDStr, userID, msgID, message)

	data := make(map[string]interface{})
	msgData := models.GetMsgData(userID, msgID, models.MessageCmdMsg, message)
	websocket.AllSendMessages(appID, userID, msgData)
	data["sendResults"] = true
	controllers.Response(c, common.OK, "", data)
}
