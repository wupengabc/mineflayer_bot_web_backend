package models

import "strconv"

type User struct {
	ID         int    `xorm:"'id' pk autoincr"`                // 主键，自增
	Username   string `xorm:"'username' notnull varchar(255)"` // 用户名，非空
	Password   string `xorm:"'password' notnull varchar(255)"` // 密码，非空
	Permission int    `xorm:"'permission' notnull default(0)"` // 权限，默认值 0
	Email      string `xorm:"'email' notnull"`                 // 邮箱，非空
	Type       int    `xorm:"'type' notnull default(0)"`       // 类型，默认值 0
}

// Login
// 0 登录成功 1 用户名不存在 2 密码错误 3 数据库错误
func Login(username, password string) (*User, int) {
	UsernameCheck, err := Db.Where("username = ? or email = ?", username, username).Get(&User{})
	if err != nil {
		return nil, 3
	}
	if UsernameCheck {
		var user User
		_, err1 := Db.Where("username = ? or email = ?", username, username).Get(&user)
		if err1 != nil {
			return nil, 3
		}
		if user.Password == password {
			return &user, 0
		} else {
			return nil, 2
		}
	}
	return nil, 1
}

// Register 0 用户名已存在 1 注册成功 2 注册失败 3 数据库错误
func Register(username, password, email string) (bool, string) {
	UsernameCheck, err := Db.Where("username = ?", username).Get(&User{})
	if err != nil {
		return false, "数据库错误, 注册时出错, 请重试"
	}
	if UsernameCheck {
		return false, "用户名已存在, 请更换用户名后重试"
	}
	var user User
	user.Username = username
	user.Password = password
	user.Email = email
	Permission, result := GetDefaultRegPermission()
	if !result {
		return false, "数据库错误, 注册时出错, 请重试"
	}
	user.Permission, _ = strconv.Atoi(Permission)
	user.Type = 0
	result2, err2 := Db.Insert(&user)
	if err2 != nil {
		return false, "数据库错误, 注册时出错, 请重试"
	}
	if result2 > 0 {
		return true, ""
	} else {
		return false, "注册失败, 数据库错误, 请重试"
	}
}

func DeleteUserByUsername(username string) (bool, string) {
	result, err := Db.Where("username = ?", username).Delete(&User{})
	if err != nil {
		return false, "数据库错误, 请重试"
	}
	if result > 0 {
		return true, ""
	} else {
		return false, "数据库错误, 请重试"
	}
}

func CheckEmail(email string) (bool, string) {
	EmailCheck, err := Db.Where("email = ?", email).Get(&User{})
	if err != nil {
		return false, "数据库错误, 检测邮箱时出错"
	}
	if EmailCheck {
		return false, "邮箱已存在"
	}
	return true, ""
}

func CheckEmailOrUsernameExist(email string) (bool, string, User) {
	var user1 User
	EmailCheck, err := Db.Where("email = ?", email).Get(&user1)
	if err != nil {
		return false, "数据库错误, 检测邮箱时出错", User{}
	}
	if EmailCheck {
		return true, "", user1
	}
	var user2 User
	UsernameCheck, err := Db.Where("username = ?", email).Get(&user2)
	if err != nil {
		return false, "数据库错误, 检测用户名时出错", User{}
	}
	if UsernameCheck {
		return true, "", user2
	}
	return false, "用户名或者邮箱不存在", User{}
}

func ResetPasswordByUsername(username, password string) (bool, string) {
	_, err := Db.Where("username = ?", username).Cols("password").Update(&User{Password: password})
	if err != nil {
		return false, "数据库错误, 请重试"
	}
	return true, ""
}

func GetUserCount() (int64, error) {
	return Db.Count(&User{})
}
