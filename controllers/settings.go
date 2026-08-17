package controllers

import (
	"api_server/models"
	"encoding/json"
	"fmt"
)

func (c *MainController) GetDownloadUrl() {
	c.EnableRender = false
	url, result := models.GetDownloadUrl()
	if !result {
		c.Data["json"] = map[string]string{
			"url":    "数据库连接错误, 请联系管理员检查后台配置",
			"status": "error",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	if url == "" {
		c.Data["json"] = map[string]string{
			"url":    "管理员还未配置资源下载路径",
			"status": "error",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]string{
		"url":    url,
		"status": "success",
	}
	err := c.ServeJSON()
	if err != nil {
		return
	}
}

func (c *MainController) GetGameVersions() {
	c.EnableRender = false
	checkLogin, _ := CheckIsLogin(c, "未登录, 无法获取支持的Minecraft版本", nil)
	if !checkLogin {
		return
	}
	gameVersions, err2 := models.GetGameVersions()
	if !err2 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取游戏版本失败",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	if gameVersions == "" {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "管理员还未配置游戏版本",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "游戏版本获取成功",
		"data":    gameVersions,
	}
	err3 := c.ServeJSON()
	if err3 != nil {
		return
	}
}

func (c *MainController) GetServerList() {
	checkLogin, _ := CheckIsLogin(c, "未登录, 无法获取服务器列表", nil)
	if !checkLogin {
		return
	}
	result, err := models.GetServerIdDescList()
	if err != nil {
		fmt.Println(err)
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取服务器列表失败",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取服务器列表成功",
		"data":    result,
	}
	err = c.ServeJSON()
}

func (c *MainController) GetUpdateLog() {
	updateLog, result := models.GetUpdateLog()
	if !result {
		c.Data["json"] = map[string]string{
			"message": "数据库连接错误, 请联系管理员检查后台配置",
			"status":  "error",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	updateLogToJsonStr, err3 := json.Marshal(updateLog)
	if err3 != nil {
		c.Data["json"] = map[string]string{
			"status":  "error",
			"message": "获取更新日志失败",
		}
		err := c.ServeJSON()
		if err != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]string{
		"status": "success",
		"data":   string(updateLogToJsonStr),
	}
	err := c.ServeJSON()
	if err != nil {
		return
	}
}
