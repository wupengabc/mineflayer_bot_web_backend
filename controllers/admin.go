package controllers

import (
	"api_server/models"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

func (c *MainController) CheckAdminPermission() {
	if c.GetSession("username") == nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "未登录",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	UserType := c.GetSession("type").(int)
	if UserType >= 1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "权限正确",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "权限不足",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
}

func (c *MainController) GetServerInfo() {
	permissionCheck, _, _ := CheckAdminPermission(c, "权限不足, 无法获取服务器信息", nil)
	if !permissionCheck {
		return
	}
	ServerCount, err2 := models.GetServerCount()
	BotCount, err3 := models.GetBotCount()
	UserCount, err4 := models.GetUserCount()
	UpdateLog, err5 := models.GetUpdateLog()
	LogCount, err7 := models.GetLogCount()
	UpdateCount := len(UpdateLog)
	GoVersion := models.GetGolangVersion()
	ServerTime := models.GetSystemTime()
	TotalMem, FreeMem := models.GetMemoryInfo()
	CpuType := models.GetSystemCpuType()
	ServerSystemVersion := models.GetSystemVersion()
	if err2 != nil || err3 != nil || err4 != nil || !err5 || err7 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库连接错误, 请联系管理员检查后台配置",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "获取成功",
			"data": map[string]interface{}{
				"serverCount": ServerCount,
				"botCount":    BotCount,
				"userCount":   UserCount,
				"updateCount": UpdateCount,
				"goVersion":   GoVersion,
				"serverTime":  ServerTime,
				"memory": map[string]interface{}{
					"totalMem": TotalMem,
					"freeMem":  FreeMem,
				},
				"cpuType":             CpuType,
				"serverSystemVersion": ServerSystemVersion,
				"logCount":            LogCount,
			},
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
}

func (c *MainController) GetLog() {
	permissionCheck, _, _ := CheckAdminPermission(c, "权限不足, 无法获取日志", nil)
	if !permissionCheck {
		return
	}
	type GetLogData struct {
		Page  int    `json:"page"`
		Limit int    `json:"limit"`
		Type  string `json:"type"`
	}
	var getLogData GetLogData
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &getLogData)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	if getLogData.Type == "all" {
		logList, err2 := models.GetAllLogByPageLimit(getLogData.Page, getLogData.Limit)
		LogCount, err3 := models.GetLogCount()
		if err2 != nil || err3 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "数据库连接错误, 请联系管理员检查后台配置",
			}
			err31 := c.ServeJSON()
			if err31 != nil {
				return
			}
			return
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "获取成功",
				"data":    logList,
				"count":   LogCount,
			}
			err33 := c.ServeJSON()
			if err33 != nil {
				return
			}
			return
		}
	} else {
		logList, err2 := models.GetLogByTypePageLimit(getLogData.Type, getLogData.Page, getLogData.Limit)
		LogCount, err3 := models.GetLogCountByType(getLogData.Type)
		if err2 != nil || err3 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "数据库连接错误, 请联系管理员检查后台配置",
			}
			err32 := c.ServeJSON()
			if err32 != nil {
				return
			}
			return
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "获取成功",
				"data":    logList,
				"count":   LogCount,
			}
			err31 := c.ServeJSON()
			if err31 != nil {
				return
			}
		}
	}
}

func (c *MainController) GetServerSetting() {
	permissionCheck, _, _ := CheckAdminPermission(c, "权限不足, 获取服务器设置失败", nil)
	if !permissionCheck {
		return
	}
	ServerSetting, result := models.GetServerSetting()
	if !result {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库连接错误, 请联系管理员检查后台配置",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取成功",
		"data":    ServerSetting,
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
	return
}

func (c *MainController) GetUserSetting() {
	permissionCheck, _, _ := CheckAdminPermission(c, "权限不足, 获取用户设置失败", nil)
	if !permissionCheck {
		return
	}
	UserSetting, result := models.GetUserSetting()
	if !result {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库连接错误, 请联系管理员检查后台配置",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取成功",
		"data":    UserSetting,
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
}

func (c *MainController) ChangeServerSetting() {
	permissionCheck, _, _ := CheckAdminPermission(c, "权限不足, 无法修改服务器设置", nil)
	if !permissionCheck {
		return
	}
	username := c.GetSession("username")
	type ChangeServerSettingData struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	var changeServerSettingData ChangeServerSettingData
	err1 := json.Unmarshal(c.Ctx.Input.RequestBody, &changeServerSettingData)
	if err1 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "请求参数错误",
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	models.InsertLog(username.(string), "尝试修改服务器设置 "+changeServerSettingData.Key+" 为 "+changeServerSettingData.Value, "system")
	result := models.ChangeSetting(changeServerSettingData.Key, changeServerSettingData.Value)
	if !result {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "修改失败, 请检查后台",
		}
		err12 := c.ServeJSON()
		if err12 != nil {
			return
		}
		return
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "修改成功",
		}
		err13 := c.ServeJSON()
		if err13 != nil {
			return
		}
	}
}

func (c *MainController) GetAdminUpdateLog() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 获取后台更新日志失败", nil)
	if !checkPermission {
		return
	}
	updateLog, result := models.GetAdminUpdateLog()
	if !result {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库连接错误, 请联系管理员检查后台配置",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "获取成功",
			"data":    updateLog,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
}

func (c *MainController) RefreshAllSetting() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 刷新所有设置失败", nil)
	if !checkPermission {
		return
	}
	models.InsertLog(c.GetSession("username").(string), "尝试刷新所有设置", "system")
	result := models.InitSettingListMap()
	if !result {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "刷新失败, 请联系管理员检查后台配置",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "刷新成功",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
}

func (c *MainController) UploadMusic() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 上传音乐失败", nil)
	if !checkPermission {
		return
	}
	musicName := c.GetString("musicName")
	if musicName == "" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "音乐名不能为空",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	artist := c.GetString("artist")
	if artist == "" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "歌手名不能为空",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	musicFile, _, err := c.GetFile("musicFile")
	uuid2 := uuid.New()
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "上传失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	defer func(musicFile multipart.File) {
		err2 := musicFile.Close()
		if err2 != nil {
			return
		}
	}(musicFile)
	uploadDir := "upload/music"
	if _, err3 := os.Stat(uploadDir); os.IsNotExist(err3) {
		err4 := os.MkdirAll(uploadDir, os.ModePerm)
		if err4 != nil {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "创建目录失败",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		}
	}
	musicPath := filepath.Join(uploadDir, uuid2.String()+".mp3")
	err4 := c.SaveToFile("musicFile", musicPath)
	if err4 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "保存失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	coverBlob, _, err5 := c.GetFile("coverFile")
	if err5 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "上传失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	defer func(coverBlob multipart.File) {
		err6 := coverBlob.Close()
		if err6 != nil {
			return
		}
	}(coverBlob)
	coverData, err6 := io.ReadAll(coverBlob)
	if err6 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "读取封面失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	result, err7 := models.AddMusic(uuid2.String(), musicName, musicPath, artist, coverData)
	if err7 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if result < 1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 添加失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	models.InsertLog(c.GetSession("username").(string), "上传了音乐: "+musicName, "system")
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "上传成功",
	}
	err72 := c.ServeJSON()
	if err72 != nil {
		return
	}
	return
}

func (c *MainController) DeleteMusic() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 删除音乐失败", nil)
	if !checkPermission {
		return
	}
	type DeleteMusic struct {
		Id   string `json:"id"`
		Name string `json:"name"`
	}
	var deleteMusic DeleteMusic
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &deleteMusic)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "参数错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if deleteMusic.Id == "" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "参数错误, id不能为空",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	result, err2 := models.DeleteMusicByUUID(deleteMusic.Id)
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	if result < 1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 删除失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	uploadDir := "upload/music"
	if _, err3 := os.Stat(uploadDir); os.IsNotExist(err3) {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "目录不存在",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	err4 := os.Remove(filepath.Join(uploadDir, deleteMusic.Id+".mp3"))
	if err4 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "删除失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	models.InsertLog(c.GetSession("username").(string), "删除了音乐: "+deleteMusic.Name, "system")
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "删除成功",
	}
	err5 := c.ServeJSON()
	if err5 != nil {
		return
	}
	return
}

func (c *MainController) GetAdminServerList() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 获取服务器列表失败", nil)
	if !checkPermission {
		return
	}
	ServerList, err := models.AdminGetServerList()
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器列表失败, 数据库错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取服务器列表成功",
		"data":    ServerList,
	}
	err = c.ServeJSON()
	if err != nil {
		return
	}
}

func (c *MainController) AdminGetServerInfoById() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 获取服务器信息失败", nil)
	if !checkPermission {
		return
	}
	type GetServerInfoById struct {
		Id int `json:"id"`
	}
	var getServerInfoById GetServerInfoById
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &getServerInfoById)
	fmt.Println(err)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "参数错误, id不能为空 / id类型错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(getServerInfoById.Id)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败, 数据库错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取服务器信息成功",
		"data":    ServerInfo,
	}
	err2 := c.ServeJSON()
	if err2 != nil {
		return
	}
}

func (c *MainController) AdminGetServerPingById() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 获取服务器状态失败", nil)
	if !checkPermission {
		return
	}
	type GetServerPingById struct {
		Id int `json:"id"`
	}
	var getServerPingById GetServerPingById
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &getServerPingById)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "参数错误, id不能为空 / id类型错误",
			"data":    false,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	serverInfo, err := models.GetServerInfoById(getServerPingById.Id)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败, 数据库错误",
			"data":    false,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerPing, err33 := models.Ping(serverInfo.ServerIp+":"+serverInfo.ServerPort, 5*time.Second)
	if err33 != nil {
		fmt.Println(err33)
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器状态失败, 服务器连接失败",
			"data":    false,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取服务器状态成功",
		"data":    ServerPing,
	}
	err3 := c.ServeJSON()
	if err3 != nil {
		return
	}
	return
}

func (c *MainController) GetServerSystemInfoById() {
	checkPermission, _, _ := CheckAdminPermission(c, "权限不足, 获取服务器信息失败", nil)
	if !checkPermission {
		return
	}
	type GetServerInfoById struct {
		Id int `json:"id"`
	}
	var getServerInfoById GetServerInfoById
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &getServerInfoById)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "参数错误, id不能为空 / id类型错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	ServerInfo, err := models.GetServerInfoById(getServerInfoById.Id)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败, 数据库错误",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	url := "http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key + "/api/getServerInfo"
	SystemInfo := models.GetData(url)
	if SystemInfo == "" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器信息失败, 请检查服务器是否正常启动",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取服务器信息成功",
		"data":    SystemInfo,
	}
	err2 := c.ServeJSON()
	if err2 != nil {
		return
	}
	return
}
