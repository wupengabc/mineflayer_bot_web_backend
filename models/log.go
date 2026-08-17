package models

type Log struct {
	Id       int    `xorm:"'id' pk autoincr"`
	Username string `xorm:"'username' notnull"`
	Content  string `xorm:"'content' notnull"`
	Time     string `xorm:"'time' notnull"`
	Type     string `xorm:"'type' notnull"`
}

func InsertLog(username, content, type1 string) {
	if len(content) > 255 {
		return
	}
	log := Log{
		Username: username,
		Content:  content,
		Time:     GetSystemTime(),
		Type:     type1,
	}
	_, err := Db.Insert(&log)
	if err != nil {
		return
	}
}

func GetAllLogByPageLimit(page, limit int) ([]Log, error) {
	var logs []Log
	err := Db.Desc("id").Limit(limit, (page-1)*limit).Find(&logs)
	if err != nil {
		return nil, err
	}
	return logs, nil
}

func GetLogByTypePageLimit(type1 string, page, limit int) ([]Log, error) {
	var logs []Log
	err := Db.Where("type = ?", type1).Desc("id").Limit(limit, (page-1)*limit).Find(&logs)
	if err != nil {
		return nil, err
	}
	return logs, nil
}

func GetLogCount() (int64, error) {
	count, err := Db.Count(&Log{})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetLogCountByType(type1 string) (int64, error) {
	count, err := Db.Where("type = ?", type1).Count(&Log{})
	if err != nil {
		return 0, err
	}
	return count, nil
}
