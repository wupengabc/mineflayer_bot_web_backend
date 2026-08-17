package models

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

type Setting struct {
	ID    int    `xorm:"'id' pk autoincr"`
	Key   string `xorm:"'key' notnull varchar(255)"`
	Value string `xorm:"'value' notnull TEXT"`
}

var SettingListMap = map[string]interface{}{
	"downloadUrl":          "", // 下载地址
	"gameVersions":         "",
	"permissionNum":        "0",
	"defaultRegPermission": "0",
	"defaultEmailAddress":  DefaultEmailAddress{},
	"serverKey":            "",
	"serverAddress":        "",
	"updateLog":            []DefaultUpdateLog{},
	"allowRegCode":         "", //  是否启用注册码 1 启用 2 禁用
}
var SettingList = func(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}(SettingListMap)
var SettingListMapInit = func(n map[string]interface{}) map[string]interface{} {
	p := make(map[string]interface{})
	for k, v := range n {
		p[k] = v
	}
	return p
}(SettingListMap)

func InitSettingListMap() bool {
	SettingListMap = SettingListMapInit
	return true
}

func GetSetting(key string) (setting Setting, err1 bool) {
	setting = Setting{}
	has, err2 := Db.Where("`key` = ?", key).Get(&setting)
	if err2 != nil {
		return Setting{}, false
	}
	if !has {
		return Setting{}, true
	}
	return setting, true
}

// GetDownloadUrl 资源下载地址
func GetDownloadUrl() (string, bool) {
	if SettingListMap["downloadUrl"] == "" {
		setting, err := GetSetting("downloadUrl")
		if !err {
			return "", false
		}
		SettingListMap["downloadUrl"] = setting.Value
		return SettingListMap["downloadUrl"].(string), true
	} else {
		return SettingListMap["downloadUrl"].(string), true
	}
}

// GetGameVersions Bot支持的游戏版本
func GetGameVersions() (string, bool) {
	if SettingListMap["gameVersions"] == "" {
		setting, err := GetSetting("gameVersions")
		if !err {
			return "", false
		}
		SettingListMap["gameVersions"] = setting.Value
		return SettingListMap["gameVersions"].(string), true
	} else {
		return SettingListMap["gameVersions"].(string), true
	}
}

// GetPermissionNum 每一级权限等级可添加机器人数
func GetPermissionNum() (string, bool) {
	if SettingListMap["permissionNum"] == "0" {
		setting, err := GetSetting("permissionNum")
		if !err {
			return "", false
		}
		SettingListMap["permissionNum"] = setting.Value
		return SettingListMap["permissionNum"].(string), true
	} else {
		return SettingListMap["permissionNum"].(string), true
	}
}

// GetDefaultRegPermission 默认注册等级
func GetDefaultRegPermission() (string, bool) {
	if SettingListMap["defaultRegPermission"] == "0" {
		setting, err := GetSetting("defaultRegPermission")
		if !err {
			return "", false
		}
		SettingListMap["defaultRegPermission"] = setting.Value
		return SettingListMap["defaultRegPermission"].(string), true
	} else {
		return SettingListMap["defaultRegPermission"].(string), true
	}
}

type DefaultEmailAddress struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	Sender   string `json:"sender"`
}

func GetDefaultEmailAddress() (DefaultEmailAddress, bool) {
	if reflect.DeepEqual(SettingListMap["defaultEmailAddress"], DefaultEmailAddress{}) {
		setting, err := GetSetting("defaultEmailAddress")
		if !err {
			return DefaultEmailAddress{}, false
		}
		var emailAddress DefaultEmailAddress
		clean := strings.Trim(setting.Value, "'")
		clean = strings.ReplaceAll(clean, `\"`, `"`)
		err2 := json.Unmarshal([]byte(clean), &emailAddress)
		fmt.Println(err2)
		if err2 != nil {
			return DefaultEmailAddress{}, false
		}
		SettingListMap["defaultEmailAddress"] = emailAddress
		return SettingListMap["defaultEmailAddress"].(DefaultEmailAddress), true
	} else {
		return SettingListMap["defaultEmailAddress"].(DefaultEmailAddress), true
	}
}

func GetServerKey() (string, bool) {
	if SettingListMap["serverKey"] == "" {
		setting, err := GetSetting("serverKey")
		if !err {
			return "", false
		}
		SettingListMap["serverKey"] = setting.Value
		return SettingListMap["serverKey"].(string), true
	} else {
		return SettingListMap["serverKey"].(string), true
	}
}

func GetServerAddress() (string, bool) {
	if SettingListMap["serverAddress"] == "" {
		setting, err := GetSetting("serverAddress")
		if !err {
			return "", false
		}
		SettingListMap["serverAddress"] = setting.Value
		return SettingListMap["serverAddress"].(string), true
	} else {
		return SettingListMap["serverAddress"].(string), true
	}
}

type DefaultUpdateLog struct {
	Title   string   `json:"title"`
	Date    string   `json:"date"`
	Content []string `json:"content"`
}

func GetUpdateLog() ([]DefaultUpdateLog, bool) {
	if len(SettingListMap["updateLog"].([]DefaultUpdateLog)) == 0 {
		setting, err := GetSetting("updateLog")
		if !err {
			return []DefaultUpdateLog{}, false
		}
		var updateLog []DefaultUpdateLog
		clean := strings.Trim(setting.Value, "'")
		clean = strings.ReplaceAll(clean, `\"`, `"`)
		err2 := json.Unmarshal([]byte(clean), &updateLog)
		fmt.Println(err2)
		if err2 != nil {
			return []DefaultUpdateLog{}, false
		}
		SettingListMap["updateLog"] = updateLog
		return SettingListMap["updateLog"].([]DefaultUpdateLog), true
	} else {
		return SettingListMap["updateLog"].([]DefaultUpdateLog), true
	}
}

var CheckActionList = []string{"tps", "weather", "death"}
var CheckActionListCN = []string{"tps低于12(5分钟检测一次)", "天气变化(实时更新)", "Bot死亡"}

var ReplyActionList = []string{"tps", "weather", "bangxi"}
var ReplyActionListCN = []string{"当前tps", "当前天气", "mc.bangxi.top从登录区切换到主城(请将时钟放至快捷栏第一格)"}

func GetAllowActionList() ([]string, []string, []string, []string) {
	return CheckActionList, CheckActionListCN, ReplyActionList, ReplyActionListCN
}

func GetServerSetting() (map[string]interface{}, bool) {
	serverUrlTemp, err1 := GetServerAddress()
	downloadUrlTemp, err2 := GetDownloadUrl()
	serverKeyTemp, err3 := GetServerKey()
	serverEmailTemp, err4 := GetDefaultEmailAddress()
	allowRegCodeTemp, err5 := GetAllowRegCode()

	if !err1 || !err2 || !err3 || !err4 || !err5 {
		return map[string]interface{}{}, false
	}
	return map[string]interface{}{
		"serverAddress": serverUrlTemp,
		"downloadUrl":   downloadUrlTemp,
		"serverKey":     serverKeyTemp,
		"serverEmail":   serverEmailTemp,
		"allowRegCode":  allowRegCodeTemp,
	}, true
}

func GetUserSetting() (map[string]interface{}, bool) {
	defaultRegPermission, err1 := GetDefaultRegPermission()
	permissionNum, err2 := GetPermissionNum()
	if !err1 || !err2 {
		return map[string]interface{}{}, false
	}
	return map[string]interface{}{
		"defaultRegPermission": defaultRegPermission,
		"permissionNum":        permissionNum,
	}, true
}

func GetAdminUpdateLog() (map[string]interface{}, bool) {
	updateLogTemp, err5 := GetUpdateLog()
	if !err5 {
		return map[string]interface{}{}, false
	}
	return map[string]interface{}{
		"updateLog": updateLogTemp,
	}, true
}

func GetAllowRegCode() (string, bool) {
	if SettingListMap["allowRegCode"] == "" {
		setting, err := GetSetting("allowRegCode")
		if !err {
			return "", false
		}
		SettingListMap["allowRegCode"] = setting.Value
		return SettingListMap["allowRegCode"].(string), true
	} else {
		return SettingListMap["allowRegCode"].(string), true
	}
}

func ChangeSetting(key, value string) bool {
	if !ArrContains(SettingList, key) {
		return false
	}
	_, err := Db.Where("`key` = ?", key).Update(&Setting{Value: value})
	if err != nil {
		return false
	}
	SettingListMap[key] = SettingListMapInit[key]
	return true
}
