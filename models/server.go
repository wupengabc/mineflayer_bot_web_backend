package models

type Servers struct {
	Id         int    `xorm:"'id' pk autoincr"`
	ServerIp   string `xorm:"'serverip' notnull"`
	ServerPort string `xorm:"'serverport' notnull"`
	Key        string `xorm:"'key' notnull"`
	Desc       string `xorm:"'desc' notnull"`
}

func GetServerInfoById(id int) (Servers, error) {
	var server Servers
	has, err := Db.Where("id = ?", id).Get(&server)
	if err != nil {
		return server, err
	}
	if !has {
		return server, nil
	}
	return server, nil
}

func GetServerIdDescList() ([]Servers, error) {
	var servers []Servers
	err := Db.Select("id,`desc`").Find(&servers)
	if err != nil {
		return servers, err
	}
	return servers, nil
}

func CheckServerIdBySql(id int) (bool, error) {
	has, err := Db.Where("id = ?", id).Get(&Servers{})
	if err != nil {
		return false, err
	}
	if !has {
		return false, nil
	}
	return true, nil
}

func GetServerCount() (int64, error) {
	count, err := Db.Count(&Servers{})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func AdminGetServerList() ([]Servers, error) {
	var servers []Servers
	err := Db.Find(&servers)
	if err != nil {
		return servers, err
	}
	return servers, nil
}

func CheckServerByIdKey(id int, key string) (bool, error) {
	has, err := Db.Where("id = ? and `key` = ?", id, key).Get(&Servers{})
	if err != nil {
		return false, err
	}
	if !has {
		return false, nil
	}
	return true, nil
}
