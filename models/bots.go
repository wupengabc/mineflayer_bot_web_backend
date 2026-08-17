package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"
)

type Bots struct {
	Id            int    `xorm:"'id' pk autoincr bigint"`
	Userid        int    `xorm:"'userid' notnull"`
	Botname       string `xorm:"'botname' notnull"`
	Version       string `xorm:"'version' notnull"`
	Port          string `xorm:"'port' default('25565')"`
	Ip            string `xorm:"'ip' notnull"`
	ServerId      int    `xorm:"'serverid' notnull"`
	AuthType      int    `xorm:"'authtype' notnull default(0)"`
	QuickCommand  string `xorm:"'quickcommand' json"`
	CloseWarning  int    `xorm:"'closewarning' notnull default(2)"`
	AutoReply     string `xorm:"'autoreply' notnull default('{\"status\":\"0\",\"content\":\"[]\"}') varchar(15555)"`
	AutoReconnect string `xorm:"'autoreconnect' notnull default('0')"`
}

var lockMap sync.Map

func GetBotListByUserid(userid int) ([]Bots, error) {
	var bots []Bots
	err := Db.Where("userid = ?", userid).Find(&bots)
	return bots, err
}

func CheckBotByIdUserid(id int, userid int) (bool, error, Bots) {
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	return has, err, bot
}

// AddBot 0 添加成功 1 已存在 2 数据库错误 3 数据库错误
func AddBot(botname, version, ip, port string, serverid, userid int) (int, error) {
	lock, _ := lockMap.LoadOrStore(userid, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	result, err := Db.Where("userid = ? and serverid = ? and botname = ?", userid, serverid, botname).Get(&Bots{})
	if result {
		return 1, err
	} else {
		NowTime := time.Now().UnixMilli()
		RandNum := GenerateRandomNumber(3)
		NewIdString := strconv.FormatInt(NowTime, 10) + strconv.Itoa(RandNum)
		NewId, _ := strconv.Atoi(NewIdString)
		insert, err2 := Db.Insert(&Bots{
			Id:            NewId,
			Userid:        userid,
			Botname:       botname,
			Version:       version,
			Port:          port,
			Ip:            ip,
			ServerId:      serverid,
			CloseWarning:  '2',
			QuickCommand:  "[]",
			AutoReply:     `{"status":"0","content":"[]"}`,
			AutoReconnect: "0",
		})
		if err2 != nil {
			return 2, err2
		}
		if insert > 0 {
			return 0, err2
		} else {
			return 3, err2
		}
	}
}

func GetBotCountByUserId(userid int) (int, error) {
	count, err := Db.Where("userid = ?", userid).Count(&Bots{})
	return int(count), err
}

func DeleteBotByIdUserid(id, userid int) (int64, error) {
	lock, _ := lockMap.LoadOrStore(userid, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	return Db.Where("id = ? and userid = ?", id, userid).Delete(&Bots{})
}

type QuickCommand struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	Command string `json:"command"`
}

func AddQuickCommandByIdUserid(id, userid int, name, command string) (int64, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	if name == "" || command == "" {
		return 0, fmt.Errorf("名称或命令不能为空")
	}
	// 生成唯一 ID
	NowTime := time.Now().UnixMilli()
	RandNum := GenerateRandomNumber(6)
	NewId := strconv.FormatInt(NowTime, 10) + "-" + strconv.Itoa(id) + "-" + strconv.Itoa(userid) + "-" + strconv.Itoa(RandNum)

	// 1. 查询当前 `quickcommand` JSON 字段
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("bot信息获取失败, 添加失败")
	}

	// 2. 解析 `quickcommand` JSON 字段
	var quickCommands []QuickCommand
	if bot.QuickCommand != "" {
		err = json.Unmarshal([]byte(bot.QuickCommand), &quickCommands)
		if err != nil {
			return 0, fmt.Errorf("quickcommand解析失败, 添加失败")
		}
	}
	if len(quickCommands) >= 30 {
		return 0, fmt.Errorf("quickcommand数量已达上限, 添加失败")
	}

	// 3. 添加新的 `QuickCommand`
	quickCommands = append(quickCommands, QuickCommand{
		Id:      NewId,
		Name:    name,
		Command: command,
	})

	// 4. 序列化新的 `quickCommands` 数组为 JSON
	newQuickCommandJson, err := json.Marshal(quickCommands)
	if err != nil {
		return 0, fmt.Errorf("quickcommand序列化失败, 添加失败")
	}

	// 5. 更新数据库中的 `quickcommand` 字段
	bot.QuickCommand = string(newQuickCommandJson)
	result, err := Db.Where("id = ? and userid = ?", id, userid).
		Update(&bot)

	return result, err
}

func DeleteQuickCommandByIdUseridQuickCommandId(id, userid int, QuickCommandId string) (int64, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	// 1. 查询当前 `quickcommand` JSON 字段
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("bot信息获取失败, 删除失败")
	}

	// 2. 解析 `quickcommand` JSON 字段
	var quickCommands []QuickCommand
	if bot.QuickCommand != "" {
		err = json.Unmarshal([]byte(bot.QuickCommand), &quickCommands)
		if err != nil {
			return 0, fmt.Errorf("quickcommand解析失败, 删除失败")
		}
	}

	// 3. 删除指定 `QuickCommandId` 的命令
	var newQuickCommands []QuickCommand
	for _, command := range quickCommands {
		if command.Id != QuickCommandId {
			newQuickCommands = append(newQuickCommands, command) // 保留不匹配的命令
		}
	}

	// 4. 如果没有匹配的命令，返回错误
	if len(newQuickCommands) == len(quickCommands) {
		return 0, fmt.Errorf("quickcommand不存在, 删除失败")
	}

	// 5. 序列化新的 `quickCommands` 数组为 JSON
	newQuickCommandJson, err := json.Marshal(newQuickCommands)
	if err != nil {
		return 0, fmt.Errorf("quickcommand序列化失败, 删除失败")
	}

	// 6. 更新数据库中的 `quickcommand` 字段
	if len(newQuickCommands) == 0 {
		bot.QuickCommand = "[]"
	} else {
		bot.QuickCommand = string(newQuickCommandJson)
	}
	result, err := Db.Where("id = ? and userid = ?", id, userid).Update(&bot)

	return result, err
}

func GetQuickCommandByIdUserid(id, userid int) ([]QuickCommand, error) {
	// 1. 查询数据库中对应的记录
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, fmt.Errorf("record not found")
	}

	// 2. 解析 `quickcommand` 字段中的 JSON 数据
	var quickCommands []QuickCommand
	if bot.QuickCommand != "" {
		err = json.Unmarshal([]byte(bot.QuickCommand), &quickCommands)
		if err != nil {
			return nil, err
		}
	}

	// 3. 返回解析后的 QuickCommand 数组
	return quickCommands, nil
}

func UpdateQuickCommandByIdUseridQuickCommandId(userid, id int, quickCommandId, name, command string) (int64, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	// 1. 查询数据库中对应的记录
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("record not found")
	}

	// 2. 解析 `quickcommand` 字段中的 JSON 数据
	var quickCommands []QuickCommand
	if bot.QuickCommand != "" {
		err = json.Unmarshal([]byte(bot.QuickCommand), &quickCommands)
		if err != nil {
			return 0, err
		}
	}

	// 3. 查找并更新指定 quickCommandId 的命令
	updated := false
	for i, commandItem := range quickCommands {
		if commandItem.Id == quickCommandId {
			quickCommands[i].Name = name
			quickCommands[i].Command = command
			updated = true
			break
		}
	}

	// 4. 如果没有找到指定的 quickCommandId，返回错误
	if !updated {
		return 0, fmt.Errorf("quickCommandId not found")
	}

	// 5. 序列化更新后的 quickCommands 数组为 JSON
	newQuickCommandJson, err := json.Marshal(quickCommands)
	if err != nil {
		return 0, err
	}

	// 6. 更新数据库中的 quickcommand 字段
	bot.QuickCommand = string(newQuickCommandJson)
	result, err := Db.Where("id = ? and userid = ?", id, userid).
		Update(&bot)

	return result, err
}

func UpdateCloseWarning(id, userid, closeWarning int) (bool, string) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	// 查询当前 CloseWarning 的值
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return false, err.Error()
	}
	if !has {
		return false, "没有找到对应的记录"
	}

	// 如果新的值与原值相同，跳过更新
	if bot.CloseWarning == closeWarning {
		return false, "没有更改"
	}

	if closeWarning < 0 || closeWarning > 2 {
		return false, "关闭警告值必须为1或2"
	}
	bot.CloseWarning = closeWarning
	_, err = Db.Where("id = ? and userid = ?", id, userid).
		Update(&bot)
	if err != nil {
		return false, err.Error()
	}
	return true, "修改成功"
}

// AutoReply 文档
// type {regex, content, action}
// method {regex: equal, content: equal, contain, action: equal}
// typeMessage {regex, content, action}
// messageType {content, action}
// message {content: content, action: actionResult}

type AutoReplyBase struct {
	Status  string `json:"status"`
	Content string `json:"content"`
}

type AutoReply struct {
	Id          string `json:"id"`
	Type        string `json:"type"`
	Method      string `json:"method"`
	TypeMessage string `json:"typeMessage"`
	MessageType string `json:"messageType"`
	Message     string `json:"message"`
}

func GetAutoReply(id, userid int) (AutoReplyBase, error) {
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return AutoReplyBase{}, err
	}
	if !has {
		return AutoReplyBase{}, fmt.Errorf("该Bot不属于你, 请重试")
	}

	// 2. 解析 `autoReply` 字段中的 JSON 数据
	var autoReplyBase AutoReplyBase
	if bot.AutoReply != "" {
		err = json.Unmarshal([]byte(bot.AutoReply), &autoReplyBase)
		if err != nil {
			return AutoReplyBase{}, err
		}
	}

	// 3. 返回解析后的 autoReply 数组
	return autoReplyBase, nil
}

func UpdateAutoReplyStatus(id, userid int, status string) (bool, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return false, err
	}
	if !has {
		return false, fmt.Errorf("未找到记录, 请重新创建Bot后重试")
	}
	if !CheckStatus(status) {
		return false, fmt.Errorf("状态值错误")
	}
	var autoReplyBase AutoReplyBase
	if bot.AutoReply != "" {
		err = json.Unmarshal([]byte(bot.AutoReply), &autoReplyBase)
		if err != nil {
			return false, err
		}
	}
	autoReplyBase.Status = status
	newAutoReplyJson, err := json.Marshal(autoReplyBase)
	bot.AutoReply = string(newAutoReplyJson)
	_, err = Db.Where("id = ? and userid = ?", id, userid).
		Update(&bot)
	if err != nil {
		return false, err
	}
	return true, nil
}

func AddAutoReplyContent(id, userid int, content string) (bool, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return false, err
	}
	if !has {
		return false, fmt.Errorf("未找到记录, 请重新创建Bot后重试")
	}
	var addAutoReply AutoReply
	NowTime := time.Now().UnixMilli()
	RandNum := GenerateRandomNumber(6)
	NewId := strconv.FormatInt(NowTime, 10) + "-" + strconv.Itoa(id) + "-" + strconv.Itoa(userid) + "-" + strconv.Itoa(RandNum)
	addAutoReply.Id = NewId
	err = json.Unmarshal([]byte(content), &addAutoReply)
	if err != nil {
		return false, fmt.Errorf("错误的请求格式")
	}
	result, message := CheckAutoReplyStruct(addAutoReply)
	if !result {
		return false, fmt.Errorf(message)
	}
	var autoReplyBase AutoReplyBase
	err2 := json.Unmarshal([]byte(bot.AutoReply), &autoReplyBase)
	if err2 != nil {
		return false, fmt.Errorf("错误的格式, 请重新创建Bot后再试")
	}
	var autoReply []AutoReply
	if autoReplyBase.Content != "" {
		err = json.Unmarshal([]byte(autoReplyBase.Content), &autoReply)
		if err != nil {
			return false, fmt.Errorf("错误的格式, 请重新创建Bot后再试")
		}
	}
	if len(autoReply) >= 5 {
		return false, fmt.Errorf("自动回复内容已达5条上限, 请删除一些后重试")
	}
	autoReply = append(autoReply, addAutoReply)
	newAutoReplyJson, err := json.Marshal(autoReply)
	if err != nil {
		return false, err
	}
	autoReplyBase.Content = string(newAutoReplyJson)
	newAutoReplyJson, err = json.Marshal(autoReplyBase)
	bot.AutoReply = string(newAutoReplyJson)
	_, err = Db.Where("id = ? and userid = ?", id, userid).
		Update(&bot)
	if err != nil {
		return false, err
	}
	return true, nil
}

func RemoveAutoReplyContent(id, userid int, ReplyId string) (bool, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	var bot Bots
	has, err := Db.Where("id = ? and userid = ?", id, userid).Get(&bot)
	if err != nil {
		return false, err
	}
	if !has {
		return false, fmt.Errorf("未找到记录, 请重新创建Bot后重试")
	}
	var autoReplyBase AutoReplyBase
	err2 := json.Unmarshal([]byte(bot.AutoReply), &autoReplyBase)
	if err2 != nil {
		return false, fmt.Errorf("错误的格式, 请重新创建Bot后再试")
	}
	var autoReply []AutoReply
	if autoReplyBase.Content != "" {
		err = json.Unmarshal([]byte(autoReplyBase.Content), &autoReply)
		if err != nil {
			return false, fmt.Errorf("错误的格式, 请重新创建Bot后再试")
		}
	}
	for i, v := range autoReply {
		if v.Id == ReplyId {
			autoReply = append(autoReply[:i], autoReply[i+1:]...)
			break
		}
	}
	newAutoReplyJson, err := json.Marshal(autoReply)
	if err != nil {
		return false, err
	}
	autoReplyBase.Content = string(newAutoReplyJson)
	newAutoReplyJson, err = json.Marshal(autoReplyBase)
	bot.AutoReply = string(newAutoReplyJson)
	_, err = Db.Where("id = ? and userid = ?", id, userid).
		Update(&bot)
	if err != nil {
		return false, err
	}
	return true, nil
}

func UpdateAutoReconnect(id, userid int, autoReconnectStatus string) (bool, error) {
	lock, _ := lockMap.LoadOrStore(id, &sync.Mutex{})
	locker := lock.(*sync.Mutex)
	locker.Lock()
	defer locker.Unlock()
	result, err := Db.Where("id = ? and userid = ?", id, userid).Cols("autoreconnect").Update(Bots{AutoReconnect: autoReconnectStatus})
	if err != nil {
		return false, err
	}
	if result > 0 {
		return true, nil
	} else {
		return true, nil
	}
}

func GetBotCount() (int64, error) {
	return Db.Count(&Bots{})
}
