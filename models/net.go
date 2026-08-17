package models

import (
	"bytes"
	"encoding/json"
	"github.com/levigross/grequests"
	"net"
	"time"
)

func GetData(url string) string {
	resp, err := grequests.Get(url, nil)
	if err != nil {
		return ""
	}
	return resp.String()
}

func PostData(url string, data string) string {
	resp, err := grequests.Post(url, &grequests.RequestOptions{
		JSON: data,
	})
	if err != nil {
		return ""
	}
	return resp.String()
}

func PostJSON(url string, payload interface{}) string {
	// 将 payload 编码为 JSON 字符串
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return ""
	}

	resp, err := grequests.Post(url, &grequests.RequestOptions{
		RequestBody: bytes.NewReader(jsonBytes),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	})
	if err != nil {
		return ""
	}
	return resp.String()
}

func Ping(address string, timeout time.Duration) (bool, error) {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false, err
	}
	defer func(conn net.Conn) {
		err2 := conn.Close()
		if err2 != nil {
			return
		}
	}(conn)
	return true, nil
}
