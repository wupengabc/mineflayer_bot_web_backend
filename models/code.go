package models

import (
	"strconv"
	"time"
)

// Code type 0 注册码 1 注册验证码 2 忘记密码验证码 3 升级码
type Code struct {
	Id      int    `xorm:"'id' pk autoincr"`
	Code    string `xorm:"'code' notnull varchar(255)"`
	AddTime string `xorm:"'addtime' notnull DATETIME"`
	Address string `xorm:"'address'"`
	Type    int    `xorm:"'type' notnull"`
}

// CheckRegisterCode 检查注册码 0 数据库错误 1 不存在 2 正确
func CheckRegisterCode(code string) (bool, string) {
	var code1 Code
	has, err := Db.Where("code = ?", code).And("type = ?", 0).Get(&code1)
	if err != nil {
		return false, "数据库错误, 检查注册码失败, 请重试"
	}
	if has {
		return true, ""
	}
	return false, "注册码不存在, 请检查后重试"
}

func DeleteRegisterCode(code string) (bool, string) {
	var code1 Code
	result, err := Db.Where("code = ? and type = ?", code, 0).Delete(&code1)
	if err != nil {
		return false, "数据库错误, 请重试"
	}
	if result == 0 {
		return false, "数据库错误, 请重试"
	}
	return true, ""
}

func CheckGetRegCode(address string, type1 int) (bool, string) {
	var code1 Code
	has, err := Db.Where("address = ? and type = ?", address, type1).Get(&code1)
	if err != nil {
		return false, "数据库错误, 检测获取时间失败, 请重试"
	}
	if !has {
		return true, ""
	}
	nowTime := time.Now().Local()
	addTime, err2 := time.ParseInLocation("2006-01-02 15:04:05", code1.AddTime, nowTime.Location())
	if err2 != nil {
		return false, "数据库错误, 检测获取时间失败, 请重试"
	}
	if nowTime.Sub(addTime).Minutes() < 5 {
		return false, "该邮箱已获取验证码, 获取验证码后5分钟后才能再次获取验证码, 剩余时间" + strconv.Itoa(int(300-nowTime.Sub(addTime).Seconds())) + "秒"
	}
	_, err3 := Db.Where("address = ? and type = ?", address, type1).Delete(&code1)
	if err3 != nil {
		return false, "数据库错误, 请重试"
	}
	return true, ""
}

func InsertRegCode(code, address string, type1 int) (bool, string) {
	nowTime := time.Now().Local()
	addTime := nowTime.Format("2006-01-02 15:04:05")
	code1 := Code{
		Code:    code,
		AddTime: addTime,
		Address: address,
		Type:    type1,
	}
	_, err := Db.Insert(&code1)
	if err != nil {
		return false, "数据库错误, 请重试"
	}
	return true, ""
}

func CheckEmailCode(code, address string, type1 int) (bool, string) {
	var code1 Code
	has, err := Db.Where("code = ? and address = ? and type = ?", code, address, type1).Get(&code1)
	if err != nil {
		return false, "数据库错误, 检测验证码失败, 请重试"
	}
	if !has {
		return false, "验证码错误, 请检查后重试"
	}
	return true, ""
}

func DeleteEmailCode(code, address string, type1 int) (bool, string) {
	var code1 Code
	result, err := Db.Where("code = ? and address = ? and type = ?", code, address, type1).Delete(&code1)
	if err != nil {
		return false, "数据库错误, 请重试"
	}
	if result == 0 {
		return false, "验证码不存在, 请重试"
	}
	return true, ""
}
