package models

import (
	"crypto/tls"
	"fmt"
	"gopkg.in/gomail.v2"
	"strconv"
)

func SendEmail(to, subject, body string) bool {
	emailSetting, result1 := GetDefaultEmailAddress()
	if !result1 {
		return false
	}
	port, _ := strconv.Atoi(emailSetting.Port)
	m := gomail.NewMessage()
	m.SetHeader("From", m.FormatAddress(emailSetting.Username, emailSetting.Sender))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)
	d := gomail.NewDialer(emailSetting.Host, port, emailSetting.Username, emailSetting.Password)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	err := d.DialAndSend(m)
	if err != nil {
		fmt.Println(err)
		return false
	} else {
		return true
	}
}
