package controllers

import (
	"api_server/models"
	"encoding/json"
	"strconv"
)

func LoginCheck(username string, password string) (bool, interface{}, *models.User) {
	userData, result := models.Login(username, password)
	if result == 0 {
		result1 := map[string]interface{}{
			"status":  "success",
			"message": "检查成功, 成功绑定账号",
		}
		return true, result1, userData
	} else if result == 1 {
		result1 := map[string]interface{}{
			"status":  "error",
			"message": "用户名或邮箱不存在，请检查用户名或邮箱",
		}
		return false, result1, nil
	} else if result == 2 {
		result1 := map[string]interface{}{
			"status":  "error",
			"message": "密码错误，请检查密码",
		}
		return false, result1, nil
	} else if result == 3 {
		result1 := map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 请联系管理员检查数据库",
		}
		return false, result1, nil
	} else {
		result2 := map[string]interface{}{
			"status":  "error",
			"message": "未知错误",
		}
		return false, result2, nil
	}
}

type BotLoginData struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (c *MainController) CheckBind() {
	var loginData BotLoginData
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &loginData)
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
	_, msg, _ := LoginCheck(loginData.Username, loginData.Password)
	c.Data["json"] = msg
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
	return
}

type GetBotStatus struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func (c *MainController) QQBotGetBotListByUserId() {
	var loginData BotLoginData
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &loginData)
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
	checkResult, msg, userData := LoginCheck(loginData.Username, loginData.Password)
	if !checkResult {
		c.Data["json"] = msg
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	botList, err := models.GetBotListByUserid(userData.ID)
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
	intResult, _ := strconv.Atoi(result)
	c.Data["json"] = map[string]interface{}{
		"status":        "success",
		"message":       "获取机器人列表成功",
		"data":          botList,
		"permissionNum": intResult * userData.Permission,
	}
	err = c.ServeJSON()
	if err != nil {
		return
	}
}

func (c *MainController) QQBotGetBotStatusById() {
	var loginData GetBotStatus
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &loginData)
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
	checkResult, msg, userData := LoginCheck(loginData.Username, loginData.Password)
	if !checkResult {
		c.Data["json"] = msg
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	botCheckPermission, err, botInfo := models.CheckBotByIdUserid(loginData.Id, userData.ID)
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
		"userid":  userData.ID,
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
