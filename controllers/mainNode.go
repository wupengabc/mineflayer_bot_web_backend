package controllers

import (
	"api_server/models"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
	"net/http"
	"strconv"
)

var NodeSocketIoList = make(map[int]*socketio.Socket)

type NodeSocketIoHandler struct {
	Sio *socketio.Server
}

func (s NodeSocketIoHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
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
	nodeType := query.Get("type")
	if nodeType != "node" {
		http.Error(writer, "参数错误", http.StatusBadRequest)
		return
	}
	checkNode, checkError := models.CheckServerByIdKey(nodeId, nodeKey)
	if !checkNode || checkError != nil {
		http.Error(writer, "节点不存在/密钥错误", http.StatusBadRequest)
		return
	}
	s.Sio.ServeHandler(nil).ServeHTTP(writer, request)
}

func StartNodeEventListener(socket *socketio.Socket) {}
