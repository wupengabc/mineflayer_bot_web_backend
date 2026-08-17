package routers

import (
	"api_server/controllers"
	"fmt"
	beego "github.com/beego/beego/v2/server/web"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
	"net/http"
	"strconv"
)

var a = &controllers.MainController{}

func p(method string) string {
	return "post:" + method
}

func g(method string) string {
	return "get:" + method
}

func init() {
	NodeSocketIoServer := socketio.NewServer(nil, nil)
	BotSocketIoServer := socketio.NewServer(nil, nil)
	err := NodeSocketIoServer.On("connection", func(args ...any) {
		socket := args[0].(*socketio.Socket)
		r := socket.Request()
		w := r.Response()

		query := socket.Request().Query()
		roomId, err := query.Get("id")
		if roomId == "" || !err {
			http.Error(w, "参数错误：缺少 id", http.StatusBadRequest)
			return
		}

		intRoomId, err2 := strconv.Atoi(roomId)
		if err2 != nil {
			http.Error(w, "参数错误：id 不是数字", http.StatusBadRequest)
			return
		}
		if err2 != nil {
			return
		}

		// 如果存在旧socket，断开它
		oldSocket := controllers.NodeSocketIoList[intRoomId]
		if oldSocket != nil && oldSocket != socket {
			oldSocket.Disconnect(true)
		}

		// 保存新 socket
		controllers.NodeSocketIoList[intRoomId] = socket

		// 断线事件（防止旧 socket 清除新 socket）
		err2 = socket.On("disconnect", func(args ...any) {
			if controllers.NodeSocketIoList[intRoomId] == socket {
				controllers.NodeSocketIoList[intRoomId] = nil
			}
		})
		if err2 != nil {
			return
		}
		controllers.StartNodeEventListener(socket)
	})
	if err != nil {
		fmt.Println("NodeSocketIo 服务器启动失败")
		return
	}
	err = BotSocketIoServer.On("connection", func(args ...any) {
		socket := args[0].(*socketio.Socket)
		r := socket.Request()
		w := r.Response()

		query := socket.Request().Query()
		botId, err := query.Get("id")
		if botId == "" || !err {
			http.Error(w, "参数错误：缺少 id", http.StatusBadRequest)
			return
		}

		intBotId, err2 := strconv.Atoi(botId)
		if err2 != nil {
			http.Error(w, "参数错误：id 不是数字", http.StatusBadRequest)
			return
		}
		socketType, err := query.Get("type")
		if socketType == "" || !err {
			http.Error(w, "参数错误：缺少 type", http.StatusBadRequest)
			return
		}
		if socketType == "bot" {
			// 如果存在旧socket，断开它
			oldSocket := controllers.BotSocketIoList[intBotId]
			if oldSocket != nil && oldSocket != socket {
				oldSocket.Disconnect(true)
			}

			controllers.BotSocketIoList[intBotId] = socket

			// 断线事件（防止旧 socket 清除新 socket）
			err2 = socket.On("disconnect", func(args ...any) {
				if controllers.BotSocketIoList[intBotId] == socket {
					controllers.BotSocketIoList[intBotId] = nil
				}
			})
			if err2 != nil {
				return
			}
			room := socketio.Room(botId)
			socket.Join(room)
			controllers.StartServerEventListener(socket)
		} else if socketType == "client" {
			room := socketio.Room(botId)
			socket.Join(room)
			controllers.StartClientEventListener(socket)
		}
	})
	if err != nil {
		fmt.Println("BotSocketIo 服务器启动失败")
		return
	}
	beego.Router("/api/qq/checkBind", a, p("CheckBind"))
	beego.Router("/api/qq/getBotListByUserId", a, p("QQBotGetBotListByUserId"))
	beego.Router("/api/qq/getBotStatusById", a, p("QQBotGetBotStatusById"))
	beego.Router("/api/login", a, p("LoginPost"))
	beego.Router("/api/logout", a, g("Logout"))
	beego.Router("/api/loginCheck", a, g("CheckUser"))
	beego.Router("/api/getRegCode", a, "post:GetRegCode")
	beego.Router("/api/register", a, "post:RegisterPost")
	beego.Router("/api/getDownloadUrl", a, "get:GetDownloadUrl")
	beego.Router("/api/getGameVersions", a, "get:GetGameVersions")
	beego.Router("/api/getServerList", a, "get:GetServerList")
	beego.Router("/api/getBotListByUserId", a, "get:GetBotListByUserId")
	beego.Router("/api/getBotStatusById", a, "post:GetBotStatusById")
	beego.Router("/api/startBotById", a, "post:StartBotById")
	beego.Router("/api/stopBotById", a, "post:StopBotById")
	beego.Router("/api/addBot", a, "post:AddBot")
	beego.Router("/api/deleteBot", a, "post:DeleteBot")
	beego.Router("/api/getChatLog", a, "get:GetChatLog")
	beego.Router("/api/quickCommandAction", a, "post:QuickCommandAction")
	beego.Router("/api/closeWarningAction", a, "post:CloseWarningAction")
	beego.Router("/ws/:param1", &controllers.WebSocketController{}, "get:ForwardWS")
	beego.Router("/api/setViewerId", a, "post:SetViewerId")
	beego.Router("/api/sendAdminEmail", a, "post:SendAdminEmail")
	beego.Router("/api/getUpdateLog", a, "get:GetUpdateLog")
	beego.Router("/api/webViewer/*", &controllers.ProxyController{})
	beego.Router("/api/autoReplyAction", a, "post:AutoReplyAction")
	beego.Router("/api/getForgetCode", a, "post:GetForgetCode")
	beego.Router("/api/resetPasswordByCode", a, "post:ResetPasswordByCode")
	beego.Router("/api/autoReconnectAction", a, "post:AutoReconnectAction")
	beego.Router("/api/getMotd", a, p("GetServerMotd"))
	beego.Router("/api/admin/checkAdminPermission", a, "get:CheckAdminPermission")
	beego.Router("/api/admin/getServerInfo", a, "get:GetServerInfo")
	beego.Router("/api/admin/getLog", a, "post:GetLog")
	beego.Router("/api/admin/getAdminUpdateLog", a, "get:GetAdminUpdateLog")
	beego.Router("/api/admin/getServerSetting", a, "get:GetServerSetting")
	beego.Router("/api/admin/getUserSetting", a, "get:GetUserSetting")
	beego.Router("/api/admin/changeServerSetting", a, "post:ChangeServerSetting")
	beego.Router("/api/admin/refreshAllSetting", a, "get:RefreshAllSetting")
	beego.Router("/api/admin/uploadMusic", a, "post:UploadMusic")
	beego.Router("/api/admin/deleteMusic", a, "post:DeleteMusic")
	beego.Router("/api/admin/getServerList", a, "get:GetAdminServerList")
	beego.Router("/api/admin/getServerInfoById", a, "post:AdminGetServerInfoById")
	beego.Router("/api/admin/getServerPingById", a, p("AdminGetServerPingById"))
	beego.Router("/api/admin/getServerSystemInfoById", a, p("GetServerSystemInfoById"))
	beego.Router("/api/getMusicCover", a, "get:GetMusicCoverByUUID")
	beego.Router("/api/getMusicList", a, "get:GetMusicList")
	beego.Router("/api/translate", a, "post:Translate")
	beego.Router("/api/getBotInventory", a, "post:GetBotInventory")
	beego.Handler("/api/node/socket.io", &controllers.NodeSocketIoHandler{Sio: NodeSocketIoServer})
	beego.Handler("/api/bot/socket.io", &controllers.BotSocketIoHandler{Sio: BotSocketIoServer})
	beego.SetStaticPath("/upload", "upload")
	beego.SetStaticPath("/static", "static")
	beego.SetStaticPath("/assets", "assets")
	beego.SetStaticPath("/", "views")
	beego.Router("/*", &controllers.MainController{}, "get:GetIndex")
}
