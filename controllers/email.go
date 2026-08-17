package controllers

import (
	"api_server/models"
	"encoding/json"
)

func (c *MainController) SendAdminEmail() {
	type Request struct {
		To        string `json:"to"`
		Subject   string `json:"subject"`
		Content   string `json:"content"`
		ServerKey string `json:"serverKey"`
	}
	var data Request
	err1 := json.Unmarshal([]byte(c.Ctx.Input.RequestBody), &data)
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
	serverKey, check1 := models.GetServerKey()
	if !check1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "服务器内部错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	if serverKey != data.ServerKey {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "服务器密钥错误",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
		return
	}
	result := models.SendEmail(data.To, data.Subject, data.Content)
	if result {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "发送成功",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "发送失败",
		}
		err4 := c.ServeJSON()
		if err4 != nil {
			return
		}
	}
}
