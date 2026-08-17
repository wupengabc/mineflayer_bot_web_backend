package controllers

import (
	"api_server/models"
	beego "github.com/beego/beego/v2/server/web"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
	"net/http"
	"strconv"
)

var BotSocketIoList = make(map[int]*socketio.Socket)

type BotSocketIoHandler struct {
	Sio *socketio.Server
}

func (s BotSocketIoHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	botId, err := strconv.Atoi(query.Get("id"))
	if err != nil {
		http.Error(writer, "参数错误", http.StatusBadRequest)
		return
	}
	connType := query.Get("type")
	if connType == "bot" {
		nodeId, err := strconv.Atoi(query.Get("id"))
		if err != nil {
			http.Error(writer, "参数错误", http.StatusBadRequest)
			return
		}
		nodeKey := query.Get("key")
		if nodeKey == "" {
			http.Error(writer, "参数错误", http.StatusBadRequest)
			return
		}
		checkNode, checkError := models.CheckServerByIdKey(nodeId, nodeKey)
		if !checkNode || checkError != nil {
			http.Error(writer, "节点不存在/密钥错误", http.StatusBadRequest)
			return
		}
	} else if connType != "client" {
		session, err2 := beego.GlobalSessions.SessionStart(writer, request)
		if err2 != nil {
			http.Error(writer, "身份验证失败, 请登陆后重试", http.StatusBadRequest)
			return
		}
		userid := session.Get(request.Context(), "userid")
		if userid == nil {
			http.Error(writer, "身份验证失败, 请登陆后重试", http.StatusBadRequest)
			return
		}
		checked, err3, _ := models.CheckBotByIdUserid(botId, userid.(int))
		if !checked || err3 != nil {
			http.Error(writer, "机器人不存在/无权限", http.StatusBadRequest)
			return
		}
	} else {
		http.Error(writer, "身份验证失败, 请重试", http.StatusBadRequest)
		return
	}
	s.Sio.ServeHandler(nil).ServeHTTP(writer, request)
}

func StartClientEventListener(socket *socketio.Socket) {}
func StartServerEventListener(socket *socketio.Socket) {}
