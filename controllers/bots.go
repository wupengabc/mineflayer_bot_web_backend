package controllers

import (
	"api_server/models"
	"api_server/utils"
	"context"
	"encoding/json"
	"fmt"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"strconv"
	"time"
)

func (c *MainController) GetBotListByUserId() {
	loginCheck, userid := CheckIsLogin(c, "未登录, 无法获取Bot列表", nil)
	if !loginCheck {
		return
	}
	botList, err := models.GetBotListByUserid(userid.(int))
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取机器人列表失败",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	result, err2 := models.GetPermissionNum()
	if !err2 || result == "" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "管理员还未配置权限数量",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	}
	c.Data["json"] = map[string]interface{}{
		"status":        "success",
		"message":       "获取机器人列表成功",
		"data":          botList,
		"permissionNum": result,
	}
	err = c.ServeJSON()
	if err != nil {
		return
	}
}

func (c *MainController) GetBotStatusById() {
	loginCheck, userid := CheckIsLogin(c, "未登录, 无法获取机器人状态", nil)
	if !loginCheck {
		return
	}
	type BotStatus struct {
		Id int `json:"id"`
	}
	var botStatus BotStatus
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &botStatus)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		fmt.Println(err)
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	botCheckPermission, err, botInfo := models.CheckBotByIdUserid(botStatus.Id, userid.(int))
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取机器人状态失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if !botCheckPermission {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "没有权限获取该机器人状态",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(botInfo.ServerId)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	CheckUrl := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/getBotStatus"
	CheckData := map[string]interface{}{
		"userid":  userid,
		"botname": botInfo.Botname,
		"id":      botInfo.Id,
	}
	CheckDataToJson, _ := json.Marshal(CheckData)
	CheckResult := models.PostData(CheckUrl, string(CheckDataToJson))
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取机器人状态成功",
		"data":    CheckResult,
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
}

func (c *MainController) StartBotById() {
	loginCheck, userid := CheckIsLogin(c, "未登录, 无法开启机器人", nil)
	if !loginCheck {
		return
	}
	type BotStatus struct {
		Id int `json:"id"`
	}
	var botStatus BotStatus
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &botStatus)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		fmt.Println(err)
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	botCheckPermission, err, botInfo := models.CheckBotByIdUserid(botStatus.Id, userid.(int))
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "开启Bot失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if !botCheckPermission {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "没有权限开启该Bot",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(botInfo.ServerId)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerKey, result2 := models.GetServerKey()
	if !result2 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "服务器内部错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerAddress, result3 := models.GetServerAddress()
	if !result3 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "服务器内部错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	var CheckData = map[string]interface{}{
		"userid":        userid,
		"botInfo":       botInfo,
		"serverAddress": ServerAddress,
		"serverKey":     ServerKey,
		"userEmail":     c.GetSession("email").(string),
		"username":      c.GetSession("username").(string),
	}
	CheckDataToJson, _ := json.Marshal(CheckData)
	socket, ok := NodeSocketIoList[ServerInfo.Id]
	if !ok || socket == nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "发起开启请求失败, 错误原因: 子节点未连接",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	err = socket.Emit("startBot", CheckDataToJson)
	models.InsertLog(c.GetSession("username").(string), "发起开启Bot请求, BotName: "+botInfo.Botname, "bot")
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "发起开启请求失败, 错误原因: 子节点未连接",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "发起开启请求成功",
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
}

func (c *MainController) StopBotById() {
	loginCheck, userid := CheckIsLogin(c, "未登录, 无法关闭机器人", nil)
	if !loginCheck {
		return
	}
	type BotStatus struct {
		Id int `json:"id"`
	}
	var botStatus BotStatus
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &botStatus)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		fmt.Println(err)
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	botCheckPermission, err, botInfo := models.CheckBotByIdUserid(botStatus.Id, userid.(int))
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "关闭Bot失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if !botCheckPermission {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "没有权限关闭该Bot",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(botInfo.ServerId)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	CheckUrl := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/stopBot"
	CheckData := map[string]interface{}{
		"userid":  userid,
		"botname": botInfo.Botname,
	}
	CheckDataToJson, _ := json.Marshal(CheckData)
	CheckResult := models.PostData(CheckUrl, string(CheckDataToJson))
	models.InsertLog(c.GetSession("username").(string), "发起关闭Bot请求, BotName: "+botInfo.Botname, "bot")
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "发起关闭请求成功, 请等待状态刷新",
		"data":    CheckResult,
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
}

type WebSocketController struct {
	beego.Controller
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (c *WebSocketController) ForwardWS() {
	c.EnableRender = false
	userid := c.GetSession("userid")

	if c.GetSession("username") == nil {
		c.sendWSError("用户未登录")
		return
	}

	botId, err := strconv.Atoi(c.Ctx.Input.Param(":param1"))
	if err != nil {
		c.sendWSError("Bot ID 参数错误")
		return
	}

	botCheckPermission, err, botInfo := models.CheckBotByIdUserid(botId, userid.(int))
	if !botCheckPermission || err != nil {
		c.sendWSError("您没有权限访问该Bot")
		return
	}

	serverInfo, err := models.GetServerInfoById(botInfo.ServerId)
	if err != nil {
		c.sendWSError("获取服务器详细信息失败")
		return
	}

	useridString := strconv.Itoa(userid.(int))
	targetWSURL := "ws://" + serverInfo.ServerIp + ":" + serverInfo.ServerPort + "/" + serverInfo.Key + "/ws/" + useridString + "-" + botInfo.Botname

	// 升级为 WebSocket 连接
	clientConn, err := upgrader.Upgrade(c.Ctx.ResponseWriter, c.Ctx.Request, nil)
	if err != nil {
		return
	}

	// 设置连接参数
	clientConn.SetReadLimit(512 * 1024) // 512KB
	err12314 := clientConn.SetReadDeadline(time.Now().Add(60 * time.Second))
	if err12314 != nil {
		return
	}
	clientConn.SetPongHandler(func(string) error {
		err2123424 := clientConn.SetReadDeadline(time.Now().Add(60 * time.Second))
		if err2123424 != nil {
			return err2123424
		}
		return nil
	})

	// 连接目标 WebSocket 服务器，设置超时
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	serverConn, _, err := dialer.Dial(targetWSURL, nil)
	if err != nil {
		err1234 := clientConn.WriteMessage(websocket.TextMessage, []byte("连接目标 WebSocket 服务器失败"))
		if err1234 != nil {
			return
		}
		err12313234 := clientConn.Close()
		if err12313234 != nil {
			return
		}
		return
	}

	// 设置服务端连接参数
	serverConn.SetReadLimit(512 * 1024)
	err1242 := serverConn.SetReadDeadline(time.Now().Add(60 * time.Second))
	if err1242 != nil {
		return
	}
	serverConn.SetPongHandler(func(string) error {
		err4442 := serverConn.SetReadDeadline(time.Now().Add(60 * time.Second))
		if err4442 != nil {
			return err4442
		}
		return nil
	})

	// 启动代理
	c.proxyWebSocket(clientConn, serverConn)
}

// sendWSError 发送 WebSocket 错误消息
func (c *WebSocketController) sendWSError(message string) {
	clientConn, err := upgrader.Upgrade(c.Ctx.ResponseWriter, c.Ctx.Request, nil)
	if err != nil {
		return
	}
	defer func(clientConn *websocket.Conn) {
		err23444 := clientConn.Close()
		if err23444 != nil {

		}
	}(clientConn)

	err2342 := clientConn.WriteMessage(websocket.TextMessage, []byte(message))
	if err2342 != nil {
		return
	}

	// 等待一小段时间确保消息发送完成
	time.Sleep(100 * time.Millisecond)
}

// proxyWebSocket 代理 WebSocket 连接
func (c *WebSocketController) proxyWebSocket(clientConn, serverConn *websocket.Conn) {
	defer func() {
		recover()
		err := clientConn.Close()
		if err != nil {
			return
		}
		err554 := serverConn.Close()
		if err554 != nil {
			return
		}
	}()

	// 使用 context 来控制 goroutine 的生命周期
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 错误通道，用于在任一方向出现错误时通知另一方向停止
	errChan := make(chan error, 2)

	// 启动心跳检测
	go c.startHeartbeat(ctx, clientConn, serverConn)

	// 客户端到服务端的消息转发
	go func() {
		defer func() {
			if r := recover(); r != nil {
				errChan <- fmt.Errorf("client to server panic")
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				// 设置读取超时
				err445 := clientConn.SetReadDeadline(time.Now().Add(30 * time.Second))
				if err445 != nil {
					return
				}

				messageType, message, err := clientConn.ReadMessage()
				if err != nil {
					errChan <- err
					return
				}

				// 设置写入超时
				err55 := serverConn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err55 != nil {
					return
				}

				if err54 := serverConn.WriteMessage(messageType, message); err != nil {
					errChan <- err54
					return
				}
			}
		}
	}()

	// 服务端到客户端的消息转发
	go func() {
		defer func() {
			if r := recover(); r != nil {
				errChan <- fmt.Errorf("server to client panic")
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				// 设置读取超时
				err44 := serverConn.SetReadDeadline(time.Now().Add(30 * time.Second))
				if err44 != nil {
					return
				}

				messageType, message, err := serverConn.ReadMessage()
				if err != nil {
					errChan <- err
					return
				}

				// 设置写入超时
				err3 := clientConn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err3 != nil {
					return
				}

				if err33 := clientConn.WriteMessage(messageType, message); err != nil {
					errChan <- err33
					return
				}
			}
		}
	}()

	// 等待任一方向出现错误
	select {
	case <-errChan:
		cancel() // 取消 context，通知所有 goroutine 退出
	case <-ctx.Done():
		break
	}

	// 等待一小段时间让 goroutine 正常退出
	time.Sleep(100 * time.Millisecond)
}

// startHeartbeat 启动心跳检测
func (c *WebSocketController) startHeartbeat(ctx context.Context, clientConn, serverConn *websocket.Conn) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// 向客户端发送 ping
			if err := clientConn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(10*time.Second)); err != nil {
				return
			}

			// 向服务端发送 ping
			if err := serverConn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(10*time.Second)); err != nil {
				return
			}
		}
	}
}

func (c *MainController) AddBot() {
	c.EnableRender = false
	permission := c.GetSession("permission")
	permissionNum, err45 := models.GetPermissionNum()
	if !err45 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取权限数量失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法添加Bot", nil)
	if !checkLogin {
		return
	}
	type AddBotForm struct {
		Botname  string `json:"botname"`
		Version  string `json:"version"`
		Ip       string `json:"ip"`
		Port     string `json:"port"`
		ServerId int    `json:"serverid"`
	}
	var addBotForm AddBotForm
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &addBotForm)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check1, msg1 := models.CheckBotname(addBotForm.Botname)
	if !check1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg1,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check2, msg2 := models.CheckBotVersion(addBotForm.Version)
	if !check2 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg2,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check3, msg3 := models.CheckIp(addBotForm.Ip)
	if !check3 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg3,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check4, msg4 := models.CheckPort(addBotForm.Port)
	if !check4 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg4,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check5, msg5 := models.CheckServerId(addBotForm.ServerId)
	if !check5 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg5,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check6, err6 := models.GetBotCountByUserId(userid.(int))
	if err6 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 检查机器人数量失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	permissionInt := permission.(int)
	permissionNumInt, _ := strconv.Atoi(permissionNum)
	if check6 >= (permissionInt * permissionNumInt) {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "当前用户机器人数量已达上限",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	resultId, err := models.AddBot(addBotForm.Botname, addBotForm.Version, addBotForm.Ip, addBotForm.Port, addBotForm.ServerId, userid.(int))
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
		// AddBot 0 添加成功 1 已存在 2 数据库错误 3 数据库错误
	} else {
		models.InsertLog(c.GetSession("username").(string), "发起添加Bot请求, BotName: "+addBotForm.Botname, "bot")
		if resultId == 0 {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "添加成功",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
		} else if resultId == 1 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "当前服务器你已存在相同bot, 请尝试修改名称或者删除该服务器上的旧bot或者修改连接ip或者修改运行服务器后重试",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
		} else if resultId == 2 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "添加失败, 数据库错误",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else if resultId == 3 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "添加失败, 数据库错误",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "未知错误",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
		}
	}
}

func (c *MainController) DeleteBot() {
	c.EnableRender = false
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法删除Bot", nil)
	if !checkLogin {
		return
	}
	type DeleteBotForm struct {
		Id int `json:"id"`
	}
	var deleteBotForm DeleteBotForm
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &deleteBotForm)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	check, err2, botInfo := models.CheckBotByIdUserid(deleteBotForm.Id, userid.(int))
	if !check {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "该Bot不属于你, 你无法删除该Bot",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 检查机器人归属失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(botInfo.ServerId)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	CheckUrl := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/getBotStatus"
	CheckData := map[string]interface{}{
		"userid":  userid,
		"botname": botInfo.Botname,
	}
	CheckDataToJson, _ := json.Marshal(CheckData)
	CheckResult := models.PostData(CheckUrl, string(CheckDataToJson))
	type CheckResultJson struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}
	var checkResultJson CheckResultJson
	err3 := json.Unmarshal([]byte(CheckResult), &checkResultJson)
	if err3 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取Bot运行状态失败, 无法删除该Bot, 请重试",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if checkResultJson.Status == "running" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "该Bot正在运行, 请先停止Bot再删除",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	} else if checkResultJson.Status == "notRun" {
		deleteResult, err4 := models.DeleteBotByIdUserid(deleteBotForm.Id, userid.(int))
		if err4 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "数据库错误, 删除机器人失败",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else {
			models.InsertLog(c.GetSession("username").(string), "发起删除Bot请求, BotName: "+botInfo.Botname, "bot")
			if deleteResult > 0 {
				c.Data["json"] = map[string]interface{}{
					"status":  "success",
					"message": "删除成功",
				}
				err1 := c.ServeJSON()
				if err1 != nil {
					return
				}
			} else {
				c.Data["json"] = map[string]interface{}{
					"status":  "error",
					"message": "删除失败, 未知错误, 请刷新后重试",
				}
				err1 := c.ServeJSON()
				if err1 != nil {
					return
				}
			}
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取Bot运行状态失败, 无法删除该Bot, 请重试",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	}
}

func (c *MainController) QuickCommandAction() {
	c.EnableRender = false
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法获取快捷指令", nil)
	if !checkLogin {
		return
	}
	type QuickCommandActionForm struct {
		Method string `json:"method"`
		Data   string `json:"data"`
	}
	var quickCommandActionForm QuickCommandActionForm
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &quickCommandActionForm)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if quickCommandActionForm.Method == "get" {
		type QuickCommandData struct {
			Id string `json:"id"`
		}
		var quickCommandData QuickCommandData
		err1 := json.Unmarshal([]byte(quickCommandActionForm.Data), &quickCommandData)
		if err1 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		IntId, err3 := strconv.Atoi(quickCommandData.Id)
		if err3 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		result, err2 := models.GetQuickCommandByIdUserid(IntId, userid.(int))
		if err2 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "数据库错误, 获取快捷命令失败",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "获取快捷命令成功",
			"data":    result,
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else if quickCommandActionForm.Method == "add" {
		type QuickCommandData struct {
			Id      string `json:"id"`
			Name    string `json:"name"`
			Command string `json:"command"`
		}
		var quickCommandData QuickCommandData
		err1 := json.Unmarshal([]byte(quickCommandActionForm.Data), &quickCommandData)
		if err1 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		IntId, err3 := strconv.Atoi(quickCommandData.Id)
		if err3 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		result, err2 := models.AddQuickCommandByIdUserid(IntId, userid.(int), quickCommandData.Name, quickCommandData.Command)
		if err2 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err2,
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		if result > 0 {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "添加快捷命令成功",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "添加快捷命令失败, 请刷新重试",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
		}
	} else if quickCommandActionForm.Method == "delete" {
		type QuickCommandData struct {
			Id             string `json:"id"`
			QuickCommandId string `json:"quickCommandId"`
		}
		var quickCommandData QuickCommandData
		err1 := json.Unmarshal([]byte(quickCommandActionForm.Data), &quickCommandData)
		if err1 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		IntId, err3 := strconv.Atoi(quickCommandData.Id)
		if err3 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		result, err2 := models.DeleteQuickCommandByIdUseridQuickCommandId(IntId, userid.(int), quickCommandData.QuickCommandId)
		if err2 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err2,
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		if result > 0 {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "删除快捷命令成功",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "删除快捷命令失败, 请刷新重试",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
		}
	} else if quickCommandActionForm.Method == "update" {
		type QuickCommandData struct {
			Id             string `json:"id"`
			QuickCommandId string `json:"quickCommandId"`
			Name           string `json:"name"`
			Command        string `json:"command"`
		}
		var quickCommandData QuickCommandData
		err1 := json.Unmarshal([]byte(quickCommandActionForm.Data), &quickCommandData)
		if err1 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		IntId, err3 := strconv.Atoi(quickCommandData.Id)
		if err3 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "请求参数错误",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		result, err2 := models.UpdateQuickCommandByIdUseridQuickCommandId(userid.(int), IntId, quickCommandData.QuickCommandId, quickCommandData.Name, quickCommandData.Command)
		if err2 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err2,
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		if result > 0 {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "更新快捷命令成功",
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "更新快捷命令失败, 请刷新重试",
			}
			err5 := c.ServeJSON()
			if err5 != nil {
				return
			}
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	}
}

func (c *MainController) GetChatLog() {
	c.EnableRender = false
	botId := c.GetString("id")
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法获取聊天记录", nil)
	if !checkLogin {
		return
	}
	IntId, _ := strconv.Atoi(botId)
	check1, _, bot := models.CheckBotByIdUserid(IntId, userid.(int))
	if !check1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "您没有权限下载该文件",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	ServerInfo, err2 := models.GetServerInfoById(bot.ServerId)
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	downloadURL := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/downloadChatLog/" + strconv.Itoa(userid.(int)) + bot.Botname + bot.Ip
	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		c.Ctx.ResponseWriter.WriteHeader(http.StatusInternalServerError)
		c.Ctx.WriteString("Failed to create request: " + err.Error())
		return
	}
	// 使用 http.Client 执行请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.Ctx.ResponseWriter.WriteHeader(http.StatusInternalServerError)
		c.Ctx.WriteString("Failed to fetch file: " + err.Error())
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)
	c.Ctx.ResponseWriter.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	c.Ctx.ResponseWriter.Header().Set("Content-Disposition", "attachment; filename="+bot.Botname+"-"+bot.Ip+".log")

	// 将目标文件的内容复制到 Beego 的响应体中
	_, err = io.Copy(c.Ctx.ResponseWriter, resp.Body)
	if err != nil {
		c.Ctx.ResponseWriter.WriteHeader(http.StatusInternalServerError)
		c.Ctx.WriteString("Failed to forward file content: " + err.Error())
		return
	}
}

func (c *MainController) CloseWarningAction() {
	c.EnableRender = false
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法获取警告状态", nil)
	if !checkLogin {
		return
	}
	type CloseWarningStatus struct {
		Id     string `json:"id"`
		Method string `json:"method"`
		Status int    `json:"status"`
	}
	var closeWarningStatus CloseWarningStatus
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &closeWarningStatus)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	IntId, _ := strconv.Atoi(closeWarningStatus.Id)
	has, err2, bot := models.CheckBotByIdUserid(IntId, userid.(int))
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 请重试",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if !has {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "您没有权限操作该Bot",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if closeWarningStatus.Method == "get" {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "获取警告状态成功",
			"data":    bot.CloseWarning,
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	} else if closeWarningStatus.Method == "set" {
		result, msg := models.UpdateCloseWarning(IntId, userid.(int), closeWarningStatus.Status)
		if result {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": msg,
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": msg,
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
}

func (c *MainController) SetViewerId() {
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法调用该api", nil)
	if !checkLogin {
		return
	}
	type SetViewerId struct {
		Id string `json:"id"`
	}
	var setViewerId SetViewerId
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &setViewerId)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	IntId, _ := strconv.Atoi(setViewerId.Id)
	has, err2, bot := models.CheckBotByIdUserid(IntId, userid.(int))
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 请重试",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if !has {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "您没有权限操作该Bot",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	err3 := c.SetSession("botid", IntId)
	if err3 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "设置会话失败",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	ServerInfo, err4 := models.GetServerInfoById(bot.ServerId)
	if err4 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败",
		}
		err5 := c.SetSession("botid", -1)
		if err5 != nil {
			return
		}
		err41 := c.ServeJSON()
		if err41 != nil {
			return
		}
		return
	}
	CheckUrl := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/getBotStatus"
	CheckData := map[string]interface{}{
		"userid":  userid,
		"botname": bot.Botname,
	}
	CheckDataToJson, _ := json.Marshal(CheckData)
	CheckResult := models.PostData(CheckUrl, string(CheckDataToJson))
	type CheckResultJson struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}
	var checkResultJson CheckResultJson
	err31 := json.Unmarshal([]byte(CheckResult), &checkResultJson)
	if err31 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取Bot运行状态失败, 无法设置会话",
		}
		err12 := c.ServeJSON()
		if err12 != nil {
			return
		}
		return
	}
	if checkResultJson.Status == "running" {
		err6 := c.SetSession("serverInfo", ServerInfo)
		if err6 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "设置会话失败",
			}
			err5 := c.SetSession("botid", -1)
			if err5 != nil {
				return
			}
			err41 := c.ServeJSON()
			if err41 != nil {
				return
			}
			return
		}
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "设置会话成功, 即将为你打开预览窗口",
		}
		err5 := c.ServeJSON()
		if err5 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "error",
		"message": "Bot未运行, 无法设置会话",
	}
	err1313 := c.SetSession("botid", -1)
	if err1313 != nil {
		return
	}
	err41 := c.ServeJSON()
	if err41 != nil {
		return
	}
}

func (c *MainController) AutoReplyAction() {
	checkLogin, userid := CheckIsLogin(c, "未登录, 无法调用该api", nil)
	if !checkLogin {
		return
	}
	type AutoReplyAction struct {
		Method  string `json:"method"`
		BotId   string `json:"botid"`
		Content string `json:"content"`
	}
	var autoReplyAction AutoReplyAction
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &autoReplyAction)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if autoReplyAction.Method == "get" {
		IntBotId, _ := strconv.Atoi(autoReplyAction.BotId)
		result, err := models.GetAutoReply(IntBotId, userid.(int))
		if err != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err.Error(),
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		CheckActionList, CheckActionListCN, ReplyActionList, ReplyActionListCN := models.GetAllowActionList()
		c.Data["json"] = map[string]interface{}{
			"status":            "success",
			"message":           "获取自动回复成功",
			"data":              result,
			"checkActionList":   CheckActionList,
			"checkActionListCN": CheckActionListCN,
			"replyActionList":   ReplyActionList,
			"replyActionListCN": ReplyActionListCN,
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else if autoReplyAction.Method == "set" {
		IntBotId, _ := strconv.Atoi(autoReplyAction.BotId)
		_, err := models.UpdateAutoReplyStatus(IntBotId, userid.(int), autoReplyAction.Content)
		if err != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err.Error(),
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "设置自动回复状态成功, Bot重启后生效",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else if autoReplyAction.Method == "add" {
		IntBotId, _ := strconv.Atoi(autoReplyAction.BotId)
		_, err := models.AddAutoReplyContent(IntBotId, userid.(int), autoReplyAction.Content)
		if err != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err.Error(),
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "添加自动回复内容成功, Bot重启后生效",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else if autoReplyAction.Method == "remove" {
		IntBotId, _ := strconv.Atoi(autoReplyAction.BotId)
		_, err := models.RemoveAutoReplyContent(IntBotId, userid.(int), autoReplyAction.Content)
		if err != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err.Error(),
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "删除自动回复内容成功",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
}

func (c *MainController) AutoReconnectAction() {
	c.EnableRender = false
	checkLogin, userid := CheckIsLogin(c, "未登录, 获取自动重连状态失败", nil)
	if !checkLogin {
		return
	}
	type AutoReconnectStatus struct {
		Id     string `json:"id"`
		Method string `json:"method"`
		Status string `json:"status"`
	}
	var autoReconnectStatus AutoReconnectStatus
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &autoReconnectStatus)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	IntId, _ := strconv.Atoi(autoReconnectStatus.Id)
	has, err2, bot := models.CheckBotByIdUserid(IntId, userid.(int))
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 请重试",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if !has {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "您没有权限操作该Bot",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if autoReconnectStatus.Method == "get" {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "获取自动重连状态成功",
			"data":    bot.AutoReconnect,
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	} else if autoReconnectStatus.Method == "set" {
		_, err := models.UpdateAutoReconnect(IntId, userid.(int), autoReconnectStatus.Status)
		if err != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": err.Error(),
			}
			err4 := c.ServeJSON()
			if err4 != nil {
				return
			}
			return
		}
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "设置自动重连状态成功, Bot重启后生效",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
}

func (c *MainController) GetBotInventory() {
	checkLogin, userid := CheckIsLogin(c, "未登录, 获取Bot库存失败", nil)
	if !checkLogin {
		return
	}
	type ReqBody struct {
		Id string `json:"id"`
	}
	var reqBody ReqBody
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &reqBody)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	IntId, _ := strconv.Atoi(reqBody.Id)
	has, err2, bot := models.CheckBotByIdUserid(IntId, userid.(int))
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "服务器错误, 请重试",
		}
		err3 := c.ServeJSON()
		if err3 != nil {
			return
		}
	}
	if !has {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "该Bot不属于你, 请重试",
		}
		err3 := c.ServeJSON()
		if err3 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(bot.ServerId)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "服务器错误, 请重试",
		}
		err3 := c.ServeJSON()
		if err3 != nil {
			return
		}
		return
	}
	GetUrl := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/getBotInventory"
	sendData := map[string]interface{}{
		"userid":  userid,
		"botname": bot.Botname,
	}
	reqData, _ := json.Marshal(sendData)
	resp := models.PostData(GetUrl, string(reqData))
	c.Data["json"] = map[string]interface{}{
		"status": "success",
		"data":   resp,
	}
	err3 := c.ServeJSON()
	if err3 != nil {
		return
	}
}

func (c *MainController) GetServerMotd() {
	type ReqBody struct {
		Addr string `json:"addr"`
	}
	var reqBody ReqBody
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &reqBody)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	motd, err := utils.MotdJava(reqBody.Addr)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "Motd获取失败",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取服务器MOTD成功",
		"data":    motd,
	}
	err4 := c.ServeJSON()
	if err4 != nil {
		return
	}
}
