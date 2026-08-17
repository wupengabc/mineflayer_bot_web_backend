package controllers

import (
	"api_server/models"
	"encoding/json"
	"strconv"
	"sync"
	"time"
)

var (
	// 使用一个映射来存储 IP 地址和最后请求时间
	ipRequestRecords = make(map[string]time.Time)
	mu               sync.Mutex // 用于确保并发安全
)

func (c *MainController) GetRegCode() {
	c.EnableRender = true
	type GetRegCodeForm struct {
		Email string `json:"email"`
	}
	var data GetRegCodeForm
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &data)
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

	// 之前的逻辑...
	check1, msg1 := models.CheckEmailFormat(data.Email)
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
	check2, msg2 := models.CheckEmail(data.Email)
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
	check3, msg3 := models.CheckGetRegCode(data.Email, 1)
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
	randCode := models.GenerateRandomNumber(6)
	check4, msg4 := models.InsertRegCode(strconv.Itoa(randCode), data.Email, 1)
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
	// 获取请求的 IP 地址
	ip := c.Ctx.Input.IP()
	now := time.Now()
	// 加锁，防止竞争条件
	mu.Lock()
	defer mu.Unlock()
	// 检查该 IP 地址是否在规定时间内已经请求
	if lastRequestTime, exists := ipRequestRecords[ip]; exists {
		if now.Sub(lastRequestTime) < 5*time.Minute {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "同一 IP 地址在 5 分钟内不能再次获取验证码。",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		}
	}
	// 更新该 IP 地址的请求时间
	ipRequestRecords[ip] = now
	c.TplName = "emailTemp.html"
	sub := "注册验证码"
	c.Data["sub"] = sub
	c.Data["content"] = "您的验证码为：" + strconv.Itoa(randCode) + "，有效期为5分钟。"
	c.Data["username"] = data.Email
	c.Data["username1"] = string([]rune(data.Email)[0])
	c.Data["time"] = time.Now().Local().Format("2006-01-02 15:04:05")
	byte1, err2 := c.RenderBytes()
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "邮件发送失败, 失败原因: 邮件渲染错误请重试",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	models.InsertLog(data.Email, "发送了注册验证码", "code")
	if models.SendEmail(data.Email, sub, string(byte1)) {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "验证码发送成功",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "验证码发送失败, 失败原因: 邮件发送失败请重试",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	}
}

func (c *MainController) GetForgetCode() {
	c.EnableRender = true
	checkLogin, _ := CheckLoginStatus(c, "已登录, 无法获取注册验证码", nil)
	if checkLogin {
		return
	}
	type GetForgetCodeForm struct {
		Email string `json:"email"`
	}
	var data GetForgetCodeForm
	body := c.Ctx.Input.RequestBody
	err := json.Unmarshal(body, &data)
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
	// 获取请求的 IP 地址
	ip := c.Ctx.Input.IP()
	now := time.Now()
	// 加锁，防止竞争条件
	mu.Lock()
	defer mu.Unlock()
	// 检查该 IP 地址是否在规定时间内已经请求
	if lastRequestTime, exists := ipRequestRecords[ip]; exists {
		if now.Sub(lastRequestTime) < 5*time.Minute {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "同一 IP 地址在 5 分钟内不能再次发起请求。",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		}
	}
	// 更新该 IP 地址的请求时间
	ipRequestRecords[ip] = now
	check1, msg1, userInfo := models.CheckEmailOrUsernameExist(data.Email)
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
	check2, msg2 := models.CheckGetRegCode(userInfo.Email, 2)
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
	randCode := models.GenerateRandomNumber(6)
	check4, msg4 := models.InsertRegCode(strconv.Itoa(randCode), userInfo.Email, 2)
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
	c.TplName = "emailTemp.html"
	sub := "忘记密码验证码"
	c.Data["sub"] = sub
	c.Data["content"] = "您正在尝试找回密码, 您的验证码为：" + strconv.Itoa(randCode) + "，有效期为5分钟。若非本人操作请忽略该邮件"
	c.Data["username"] = userInfo.Username
	c.Data["username1"] = string([]rune(userInfo.Username)[0])
	c.Data["time"] = time.Now().Local().Format("2006-01-02 15:04:05")
	byte1, err2 := c.RenderBytes()
	if err2 != nil {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "邮件发送失败, 失败原因: 邮件渲染错误请重试",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
		return
	}
	models.InsertLog(userInfo.Username, "发送了找回密码验证码", "code")
	if models.SendEmail(userInfo.Email, sub, string(byte1)) {
		c.Data["json"] = map[string]interface{}{
			"status":  "success",
			"message": "验证码发送成功",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	} else {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "验证码发送失败, 失败原因: 邮件发送失败请重试",
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return
		}
	}
}
