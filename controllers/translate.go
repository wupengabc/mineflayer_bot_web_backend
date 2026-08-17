package controllers

import (
	"api_server/models"
	"encoding/json"
	"fmt"
)

func (c *MainController) Translate() {
	checkLogin, _ := CheckIsLogin(c, "未登录, 无法调用该翻译api", nil)
	if !checkLogin {
		return
	}
	type SetViewerId struct {
		Id string `json:"id"`
	}
	type GetTranslateData struct {
		Data string `json:"data"`
	}
	var getData GetTranslateData
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &getData)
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
	result := models.PostJSON("http://156.231.141.127:38695/api/google/ai/translate", getData)
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "请求成功",
		"data":    result,
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
}
