package models

import (
	"fmt"
	"github.com/beego/beego/v2/server/web"
	_ "github.com/go-sql-driver/mysql"
	"time"
	"xorm.io/xorm"
)

var Db *xorm.Engine

func init() {
	var err error
	config := web.AppConfig
	user, _ := config.String("database_user")
	password, _ := config.String("database_password")
	dbname, _ := config.String("database_name")
	host, _ := config.String("database_host")
	port, _ := config.String("database_port")
	Db, err = xorm.NewEngine("mysql", user+":"+password+"@tcp("+host+":"+port+")/"+dbname+"?charset=utf8")
	if err != nil {
		fmt.Printf("不能连接到数据库: %v\n", err)
	}
	fmt.Println("数据库连接初始化成功")
	Db.SetConnMaxLifetime(time.Minute * 10)
	Db.SetMaxIdleConns(10)
	Db.SetMaxOpenConns(1000)
	Db.ShowSQL(false)
	AutoSyncTable(User{})
	AutoSyncTable(Setting{})
	AutoSyncTable(Bots{})
	AutoSyncTable(Log{})
	AutoSyncTable(Servers{})
	AutoSyncTable(Code{})
	AutoSyncTable(Music{})
	Db.SetConnMaxLifetime(time.Minute * 5)
}

func AutoSyncTable(tableStruct interface{}) {
	err := Db.Sync2(tableStruct)
	if err != nil {
		fmt.Println("Error syncing table:", err)
		return
	}
}
