package controllers

import (
	"api_server/models"
	"encoding/json"
)

type LoginData struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Type     string `json:"type"`
}

func (c *MainController) LoginPost() {
	checkLogin, _ := CheckLoginStatus(c, "已登录, 无法重复发起登录请求", nil)
	if checkLogin {
		return
	}
	var loginData LoginData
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
	} else {
		loginIp := c.Ctx.Input.IP()
		userData, result := models.Login(loginData.Username, loginData.Password)
		if result == 0 {
			if loginData.Type != "bot" {
				models.InsertLog(userData.Username, "登录成功, 登录IP: "+loginIp+" 登录设备: "+loginData.Type, "user")
			}
			c.Data["json"] = map[string]interface{}{
				"status":  "success",
				"message": "登录成功",
				"data":    userData,
			}
			err2 := c.SetSession("username", userData.Username)
			if err2 != nil {
				return
			}
			err3 := c.SetSession("userid", userData.ID)
			if err3 != nil {
				return
			}
			err4 := c.SetSession("permission", userData.Permission)
			if err4 != nil {
				return
			}
			err5 := c.SetSession("type", userData.Type)
			if err5 != nil {
				return
			}
			err6 := c.SetSession("email", userData.Email)
			if err6 != nil {
				return
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else if result == 1 {
			models.InsertLog(loginData.Username, "登录失败, 用户名或邮箱不存在, 登录IP: "+loginIp+" 登录设备: "+loginData.Type, "user")
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "用户名或邮箱不存在，请检查用户名或邮箱",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else if result == 2 {
			models.InsertLog(loginData.Username, "登录失败, 密码错误, 登录IP: "+loginIp+" 登录设备: "+loginData.Type, "user")
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "密码错误，请检查密码",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else if result == 3 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "数据库错误, 请联系管理员检查数据库",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
			return
		} else {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": "未知错误",
			}
			err1 := c.ServeJSON()
			if err1 != nil {
				return
			}
		}
	}
}

func (c *MainController) Logout() {
	checkLogin, _ := CheckIsLogin(c, "未登录, 注销失败", nil)
	if !checkLogin {
		return
	}
	err := c.DestroySession()
	if err != nil {
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "登出成功",
	}
	err1 := c.ServeJSON()
	if err1 != nil {
		return
	}
}

func (c *MainController) CheckUser() {
	allowRegCode, re2 := models.GetAllowRegCode()
	ResJson := map[string]interface{}{}
	if re2 {
		ResJson["allowRegCode"] = allowRegCode
	} else {
		ResJson["allowRegCode"] = "1"
	}
	checkLogin, _ := CheckIsLogin(c, "未登录, 无法获取用户信息", ResJson)
	if !checkLogin {
		return
	}
	c.Data["json"] = map[string]interface{}{
		"status":       "success",
		"message":      "已登录",
		"username":     c.GetSession("username"),
		"type":         c.GetSession("type"),
		"permission":   c.GetSession("permission"),
		"allowRegCode": ResJson["allowRegCode"],
	}
	err := c.ServeJSON()
	if err != nil {
		return
	}
}

type RegisterForm struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Username  string `json:"username"`
	RegCode   string `json:"regCode"`
	EmailCode string `json:"emailCode"`
}

func (c *MainController) RegisterPost() {
	c.EnableRender = false
	checkLogin, _ := CheckLoginStatus(c, "已登录, 无法重复发起注册请求", nil)
	if checkLogin {
		return
	}
	body := c.Ctx.Input.RequestBody
	var registerForm RegisterForm
	err1 := json.Unmarshal(body, &registerForm)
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
	check1, msg1 := models.CheckUsername(registerForm.Username)
	if !check1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg1,
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check19, _ := models.CheckEmailFormat(registerForm.Username)
	if check19 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "用户名不能为邮箱",
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check2, msg2 := models.CheckPassword(registerForm.Password)
	if !check2 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg2,
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check3, msg3 := models.CheckEmailFormat(registerForm.Email)
	if !check3 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg3,
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check4, msg4 := models.CheckEmail(registerForm.Email)
	if !check4 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg4,
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	AllowRegCodeStatus, re := models.GetAllowRegCode()
	if !re {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": "数据库错误, 请联系管理员检查数据库",
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	if AllowRegCodeStatus == "1" {
		check5, msg5 := models.CheckRegisterCode(registerForm.RegCode)
		if !check5 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": msg5,
			}
			err2 := c.ServeJSON()
			if err2 != nil {
				return
			}
			return
		}
	}
	check6, msg6 := models.CheckEmailCode(registerForm.EmailCode, registerForm.Email, 1)
	if !check6 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg6,
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check7, msg7 := models.Register(registerForm.Username, registerForm.Password, registerForm.Email)
	if !check7 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg7,
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check8, msg8 := models.DeleteRegisterCode(registerForm.RegCode)
	if !check8 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg8,
		}
		check9, msg9 := models.DeleteUserByUsername(registerForm.Username)
		if !check9 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": msg9,
			}
			err2 := c.ServeJSON()
			if err2 != nil {
				return
			}
			return
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	check10, msg10 := models.DeleteEmailCode(registerForm.EmailCode, registerForm.Email, 1)
	if !check10 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": msg10,
		}
		check9, msg9 := models.DeleteUserByUsername(registerForm.Username)
		if !check9 {
			c.Data["json"] = map[string]interface{}{
				"status":  "error",
				"message": msg9,
			}
			err2 := c.ServeJSON()
			if err2 != nil {
				return
			}
			return
		}
		err2 := c.ServeJSON()
		if err2 != nil {
			return
		}
		return
	}
	models.InsertLog(registerForm.Username, "成功注册账号", "user")
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "注册成功, 即将为你跳转登录页面",
	}
	err2 := c.ServeJSON()
	if err2 != nil {
		return
	}
}

func (c *MainController) ResetPasswordByCode() {
	c.EnableRender = false
	checkLogin, _ := CheckLoginStatus(c, "已登录, 暂不支持找回密码", nil)
	if checkLogin {
		return
	}
	type ResetPasswordForm struct {
		Email     string `json:"email"`
		EmailCode string `json:"emailCode"`
		Password  string `json:"password"`
	}
	var data ResetPasswordForm
	body := c.Ctx.Input.RequestBody
	err1 := json.Unmarshal(body, &data)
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
	check2, msg2 := models.CheckEmailCode(data.EmailCode, userInfo.Email, 2)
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
	check4, msg4 := models.DeleteEmailCode(data.EmailCode, userInfo.Email, 2)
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
	check3, msg3 := models.ResetPasswordByUsername(userInfo.Username, data.Password)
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
	models.InsertLog(userInfo.Username, "成功重置密码", "user")
	c.Data["json"] = map[string]interface{}{
		"status":  "success",
		"message": "重置密码成功, 即将为你跳转登录页面",
	}
	err2 := c.ServeJSON()
	if err2 != nil {
		return
	}
}
