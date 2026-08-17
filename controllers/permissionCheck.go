package controllers

func CheckLoginStatus(c *MainController, loginMsg string, extra map[string]interface{}) (bool, interface{}) {
	c.EnableRender = false
	userid := c.GetSession("userid")
	if userid != nil {
		errData := map[string]interface{}{
			"status":  "success",
			"message": loginMsg,
		}
		for k, v := range extra {
			errData[k] = v
		}
		c.Data["json"] = errData
		err := c.ServeJSON()
		if err != nil {
			return true, nil
		}
		return true, userid
	}
	return false, nil
}

func CheckIsLogin(c *MainController, unLoginMsg string, extra map[string]interface{}) (bool, interface{}) {
	c.EnableRender = false
	userid := c.GetSession("userid")
	if userid != nil {
		return true, userid
	}
	errData := map[string]interface{}{
		"status":  "error",
		"message": unLoginMsg,
	}
	if extra != nil {
		for k, v := range extra {
			errData[k] = v
		}
	}
	c.Data["json"] = errData
	err := c.ServeJSON()
	if err != nil {
		return false, nil
	}
	return false, nil
}

func CheckAdminPermission(c *MainController, noPermissionMsg string, extra map[string]interface{}) (bool, int, int) {
	c.EnableRender = false
	userid := c.GetSession("userid")
	if userid == nil {
		errData := map[string]interface{}{
			"status":  "error",
			"message": "未登录, 调用API失败",
		}
		if extra != nil {
			for k, v := range extra {
				errData[k] = v
			}
		}
		c.Data["json"] = errData
		err := c.ServeJSON()
		if err != nil {
			return false, 0, 0
		}
		return false, 0, 0
	}
	UserType := c.GetSession("type").(int)
	if UserType < 1 {
		c.Data["json"] = map[string]interface{}{
			"status":  "error",
			"message": noPermissionMsg,
		}
		err1 := c.ServeJSON()
		if err1 != nil {
			return false, 0, 0
		}
		return false, 0, 0
	}
	return true, userid.(int), UserType
}
