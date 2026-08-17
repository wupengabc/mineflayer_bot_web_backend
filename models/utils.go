package models

import (
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func CheckBotname(botname string) (bool, string) {
	if botname == "" {
		return false, "Bot名称不能为空"
	}
	if len(botname) > 12 {
		return false, "Bot名称不能超过12个字符"
	}
	if len(botname) < 3 {
		return false, "Bot名称不能小于3个字符"
	}
	if botname[0] == '_' {
		return false, "Bot名称不能以'_'开头"
	}
	regex := "^[a-zA-Z0-9_]+$"
	matched, _ := regexp.MatchString(regex, botname)
	if !matched {
		return false, "Bot名称只能由数字字母和字符\"_\"组成"
	}
	return true, ""
}

func CheckBotVersion(version string) (bool, string) {
	if version == "" {
		return false, "Bot版本不能为空"
	}
	result, err2 := GetGameVersions()
	if !err2 {
		return false, "Bot版本检测失败, 数据库错误, 请重试"
	}
	if result == "" {
		return false, "Bot版本检测失败, 管理员未配置版本, 请重试"
	}
	v1 := strings.Trim(result, "[]")
	if strings.Contains(v1, version) {
		return true, ""
	}
	return false, "Bot版本不存在"
}

func CheckIp(ip string) (bool, string) {
	if ip == "" {
		return false, "IP不能为空"
	}
	if len(ip) > 15 {
		return false, "IP不能超过15个字符"
	}
	if len(ip) < 7 {
		return false, "IP不能小于7个字符"
	}
	//	使用正则表达式匹配ip地址
	regex := "^((2(5[0-5]|[0-4]\\d))|[0-1]?\\d{1,2})(\\.((2(5[0-5]|[0-4]\\d))|[0-1]?\\d{1,2})){3}$"
	matched, _ := regexp.MatchString(regex, ip)
	// 用正则表达式匹配类似www.baidu.com或baidu.com之类的域名, 不需要带http协议, 也无需携带端口
	regex2 := "^([a-zA-Z0-9-]+\\.)+[a-zA-Z0-9-]{2,253}$"
	matched2, _ := regexp.MatchString(regex2, ip)
	if !matched && !matched2 {
		return false, "IP格式错误"
	}
	return true, ""
}

func CheckPort(port string) (bool, string) {
	if port == "" {
		return true, ""
	}
	if len(port) > 5 {
		return false, "端口不能超过5个字符"
	}
	if len(port) < 1 {
		return false, "端口不能小于1个字符"
	}
	//	使用正则表达式匹配端口号
	regex := "^[0-9]+$"
	matched, _ := regexp.MatchString(regex, port)
	if !matched {
		return false, "端口格式错误"
	}
	portInt, _ := strconv.Atoi(port)
	if portInt < 0 || portInt > 65535 {
		return false, "端口范围错误"
	}
	if port != "0" && string(port[0]) == "0" {
		return false, "端口不能以0开头"
	}
	return true, ""
}

func CheckServerId(serverid int) (bool, string) {
	if serverid == 0 {
		return false, "服务器ID不能为空"
	}
	result, err2 := CheckServerIdBySql(serverid)
	if err2 != nil {
		return false, "服务器ID检测失败, 数据库错误, 请重试"
	}
	if !result {
		return false, "服务器ID不存在"
	}
	return true, ""
}

// GenerateRandomNumber 根据传入的位数 n 返回 n 位随机数
func GenerateRandomNumber(n int) int {
	if n < 1 {
		return 0
	}

	// 设置随机种子，确保每次运行时生成的随机数不同
	rand.New(rand.NewSource(time.Now().UnixNano()))

	// 生成最小值和最大值
	min1 := 1
	for i := 1; i < n; i++ {
		min1 *= 10
	}

	max2 := min1 * 10

	// 生成 n 位的随机数
	randomNumber := rand.Intn(max2-min1) + min1
	return randomNumber
}

func CheckEmailFormat(email string) (bool, string) {
	if email == "" {
		return false, "邮箱不能为空"
	}
	if len(email) > 50 {
		return false, "邮箱不能超过50个字符"
	}
	if len(email) < 5 {
		return false, "邮箱不能小于5个字符"
	}
	//	使用正则表达式匹配邮箱地址
	regex := "^[a-zA-Z0-9_-]+@[a-zA-Z0-9_-]+(\\.[a-zA-Z0-9_-]+)+$"
	matched, _ := regexp.MatchString(regex, email)
	if !matched {
		return false, "邮箱格式错误"
	}
	return true, ""
}

func CheckUsername(username string) (bool, string) {
	if username == "" {
		return false, "用户名不能为空"
	}
	if len(username) > 12 {
		return false, "用户名不能超过12个字符"
	}
	if len(username) < 6 {
		return false, "用户名不能小于6个字符"
	}
	//	用户名只能包含数字或字母
	regex := "^[a-zA-Z0-9]+$"
	matched, _ := regexp.MatchString(regex, username)
	if !matched {
		return false, "用户名只能包含数字或字母"
	}
	return CheckEmail(username)
}

func CheckPassword(password string) (bool, string) {
	if password == "" {
		return false, "密码不能为空"
	}
	if len(password) > 20 {
		return false, "密码不能超过20个字符"
	}
	if len(password) < 6 {
		return false, "密码不能小于6个字符"
	}
	regex := "^[a-zA-Z0-9]+$"
	matched, _ := regexp.MatchString(regex, password)
	if !matched {
		return false, "密码只能包含数字或字母"
	}
	return true, ""
}

func CheckStatus(status string) bool {
	switch status {
	case "0":
		return true
	case "1":
		return true
	default:
		return false
	}
}

// AutoReply 文档
// type {regex, content, action}
// method {regex: equal, content: equal, contain, action: equal}
// typeMessage {regex, content, action}
// messageType {content, action}
// message {content: content, action: actionResult}

func ArrContains(arr []string, target string) bool {
	for _, str := range arr {
		if str == target {
			return true
		}
	}
	return false
}

func IsRegex(pattern string) bool {
	_, err := regexp.Compile(pattern)
	return err == nil
}

func CheckAutoReplyStruct(autoReply AutoReply) (bool, string) {
	if autoReply.Type == "" {
		return false, "类型不能为空"
	}
	if autoReply.TypeMessage == "" {
		return false, "收到的消息不能为空"
	}
	if autoReply.Method == "" {
		return false, "方法不能为空"
	}
	if autoReply.Message == "" {
		return false, "回复不能为空"
	}
	if autoReply.Id == "" {
		return false, "id不能为空"
	}
	if autoReply.Type != "regex" && autoReply.Type != "content" && autoReply.Type != "action" {
		return false, "类型错误"
	}
	if autoReply.Type == "regex" {
		if !IsRegex(autoReply.TypeMessage) {
			return false, "正则表达式格式错误"
		}
	}
	if autoReply.Type == "content" {
		if len(autoReply.TypeMessage) > 100 {
			return false, "收到的消息不能超过100个字符"
		}
	}
	if autoReply.Type == "action" {
		result := ArrContains(CheckActionList, autoReply.TypeMessage)
		if !result {
			return false, "未在允许的action列表中"
		}
	}
	if autoReply.Method != "equal" && autoReply.Method != "contain" {
		return false, "方法错误"
	}
	if autoReply.MessageType != "content" && autoReply.MessageType != "action" {
		return false, "回复类型错误"
	}
	if autoReply.MessageType == "content" {
		if len(autoReply.Message) > 100 {
			return false, "回复内容不能超过100个字符"
		}
	}
	if autoReply.MessageType == "action" {
		result := ArrContains(ReplyActionList, autoReply.Message)
		if !result {
			return false, "回复内容错误"
		}
	}
	return true, ""
}
