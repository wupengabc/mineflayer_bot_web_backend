package controllers

import (
	"api_server/models"
	beego "github.com/beego/beego/v2/server/web"
)

type MainController struct {
	beego.Controller
}

func (c *MainController) GetIndex() {
	c.EnableRender = true
	c.TplName = "index.html"
}

func (c *MainController) GetMusicCoverByUUID() {
	c.EnableRender = false
	coverUUID := c.GetString("uuid")
	if coverUUID == "" {
		c.Ctx.Output.SetStatus(404)
		return
	}
	coverData, err := models.GetCoverByUUID(coverUUID)
	if err != nil {
		c.Ctx.Output.SetStatus(404)
		return
	}
	err3 := c.Ctx.Output.Body(coverData)
	if err3 != nil {
		return
	}
}

func (c *MainController) GetMusicList() {
	c.EnableRender = false
	musicList, err := models.GetMusicInfoAll()
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "获取音乐列表失败",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "获取音乐列表成功",
		"data":    musicList,
	}
	err = c.ServeJSON()
	if err != nil {
		return
	}
	return
}
