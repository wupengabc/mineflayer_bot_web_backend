package utils

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MotdJavaInfo 表示 Java Minecraft 服务器 MOTD 的结构信息
type MotdJavaInfo struct {
	Status    string `json:"status"`    // 服务器状态
	Host      string `json:"host"`      // 最终使用的服务器 Host
	Motd      string `json:"motd"`      // MOTD 信息 (纯文本)
	MotdHtml  string `json:"motd_html"` // MOTD 信息 (HTML格式)
	Agreement int    `json:"agreement"` // 协议版本
	Version   string `json:"version"`   // 支持的游戏版本
	Online    int    `json:"online"`    // 在线人数
	Max       int    `json:"max"`       // 最大在线人数
	Sample    []struct {
		Id   string `json:"id"`   // 在线玩家 ID
		Name string `json:"name"` // 在线玩家名字
	} `json:"sample"` // 在线玩家列表
	Favicon string `json:"favicon"` // 服务器图标
	Delay   int64  `json:"delay"`   // 延迟（毫秒）
}

// motdJavaJSON 用于解析服务器返回的原始 JSON 数据
type motdJavaJSON struct {
	Description json.RawMessage `json:"description"` // MOTD 描述
	Players     struct {
		Max    int `json:"max"`
		Online int `json:"online"`
		Sample []struct {
			Id   string `json:"id"`
			Name string `json:"name"`
		} `json:"sample"`
	} `json:"players"`
	Version struct {
		Name     string `json:"name"`
		Protocol int    `json:"protocol"`
	} `json:"version"`
	Favicon string `json:"favicon"`
}

// MinecraftComponent 表示 Minecraft 文本组件
type MinecraftComponent struct {
	Text      string               `json:"text,omitempty"`
	Translate string               `json:"translate,omitempty"`
	Color     string               `json:"color,omitempty"`
	Bold      bool                 `json:"bold,omitempty"`
	Italic    bool                 `json:"italic,omitempty"`
	Underline bool                 `json:"underlined,omitempty"`
	Strike    bool                 `json:"strikethrough,omitempty"`
	Extra     []MinecraftComponent `json:"extra,omitempty"`
}

// getProtocolForHandshake 获取用于握手的协议版本
// 使用一个相对较新但兼容性好的协议版本进行握手
func getProtocolForHandshake() int32 {
	// 使用 1.20.1 的协议版本 (763)，兼容性较好
	return 763
}

// resolveMinecraftSRV 根据输入 host 是否含端口决定是否进行 SRV 查询
func resolveMinecraftSRV(host string) (string, int, error) {
	defaultPort := 25565

	// 带端口的直接使用
	if hostPart, portStr, err := net.SplitHostPort(host); err == nil {
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return "", 0, err
		}
		return hostPart, port, nil
	}

	// 不带端口，尝试 SRV 查询
	_, srvs, err := net.LookupSRV("minecraft", "tcp", host)
	if err == nil && len(srvs) > 0 {
		return strings.TrimSuffix(srvs[0].Target, "."), int(srvs[0].Port), nil
	}

	// 查询失败，使用默认端口
	return host, defaultPort, nil
}

// parseMotdComponent 解析 Minecraft 文本组件并转换为纯文本和HTML
func parseMotdComponent(comp MinecraftComponent) (string, string) {
	var plainText strings.Builder
	var htmlText strings.Builder

	// 处理当前组件的文本
	text := comp.Text
	if text == "" && comp.Translate != "" {
		text = comp.Translate // 简单处理翻译键
	}

	if text != "" {
		plainText.WriteString(text)

		// 构建HTML标签
		var tags []string
		var closeTags []string

		if comp.Bold {
			tags = append(tags, "<b>")
			closeTags = append([]string{"</b>"}, closeTags...)
		}
		if comp.Italic {
			tags = append(tags, "<i>")
			closeTags = append([]string{"</i>"}, closeTags...)
		}
		if comp.Underline {
			tags = append(tags, "<u>")
			closeTags = append([]string{"</u>"}, closeTags...)
		}
		if comp.Strike {
			tags = append(tags, "<s>")
			closeTags = append([]string{"</s>"}, closeTags...)
		}
		if comp.Color != "" {
			colorTag := fmt.Sprintf(`<span style="color: %s">`, getMinecraftColor(comp.Color))
			tags = append(tags, colorTag)
			closeTags = append([]string{"</span>"}, closeTags...)
		}

		// 写入开始标签
		for _, tag := range tags {
			htmlText.WriteString(tag)
		}

		// 写入文本内容（转义HTML特殊字符）
		escapedText := strings.ReplaceAll(text, "&", "&amp;")
		escapedText = strings.ReplaceAll(escapedText, "<", "&lt;")
		escapedText = strings.ReplaceAll(escapedText, ">", "&gt;")
		htmlText.WriteString(escapedText)

		// 写入结束标签
		for _, tag := range closeTags {
			htmlText.WriteString(tag)
		}
	}

	// 处理额外组件
	for _, extra := range comp.Extra {
		plainExtra, htmlExtra := parseMotdComponent(extra)
		plainText.WriteString(plainExtra)
		htmlText.WriteString(htmlExtra)
	}

	return plainText.String(), htmlText.String()
}

// getMinecraftColor 将 Minecraft 颜色名称转换为 CSS 颜色
func getMinecraftColor(color string) string {
	colors := map[string]string{
		"black":        "#000000",
		"dark_blue":    "#0000AA",
		"dark_green":   "#00AA00",
		"dark_aqua":    "#00AAAA",
		"dark_red":     "#AA0000",
		"dark_purple":  "#AA00AA",
		"gold":         "#FFAA00",
		"gray":         "#AAAAAA",
		"dark_gray":    "#555555",
		"blue":         "#5555FF",
		"green":        "#55FF55",
		"aqua":         "#55FFFF",
		"red":          "#FF5555",
		"light_purple": "#FF55FF",
		"yellow":       "#FFFF55",
		"white":        "#FFFFFF",
	}

	if cssColor, ok := colors[color]; ok {
		return cssColor
	}

	// 如果是十六进制颜色直接返回
	if strings.HasPrefix(color, "#") {
		return color
	}

	return "#FFFFFF" // 默认白色
}

// parseLegacyMotd 解析传统格式的 MOTD（使用 § 符号）
func parseLegacyMotd(motd string) (string, string) {
	// 移除所有格式代码得到纯文本
	re := regexp.MustCompile(`§[0-9a-fk-or]`)
	plainText := re.ReplaceAllString(motd, "")

	// 转换为HTML格式
	htmlText := motd

	// 替换颜色代码
	colorCodes := map[string]string{
		"§0": `<span style="color: #000000">`,
		"§1": `<span style="color: #0000AA">`,
		"§2": `<span style="color: #00AA00">`,
		"§3": `<span style="color: #00AAAA">`,
		"§4": `<span style="color: #AA0000">`,
		"§5": `<span style="color: #AA00AA">`,
		"§6": `<span style="color: #FFAA00">`,
		"§7": `<span style="color: #AAAAAA">`,
		"§8": `<span style="color: #555555">`,
		"§9": `<span style="color: #5555FF">`,
		"§a": `<span style="color: #55FF55">`,
		"§b": `<span style="color: #55FFFF">`,
		"§c": `<span style="color: #FF5555">`,
		"§d": `<span style="color: #FF55FF">`,
		"§e": `<span style="color: #FFFF55">`,
		"§f": `<span style="color: #FFFFFF">`,
	}

	// 替换格式代码
	formatCodes := map[string]string{
		"§l": "<b>",
		"§o": "<i>",
		"§n": "<u>",
		"§m": "<s>",
		"§r": "</span></b></i></u></s>", // 重置所有格式
	}

	// 先转义HTML特殊字符
	htmlText = strings.ReplaceAll(htmlText, "&", "&amp;")
	htmlText = strings.ReplaceAll(htmlText, "<", "&lt;")
	htmlText = strings.ReplaceAll(htmlText, ">", "&gt;")

	// 应用颜色代码
	for code, html := range colorCodes {
		htmlText = strings.ReplaceAll(htmlText, code, html)
	}

	// 应用格式代码
	for code, html := range formatCodes {
		htmlText = strings.ReplaceAll(htmlText, code, html)
	}

	return plainText, htmlText
}

// MotdJava 查询 Java Minecraft 服务器 MOTD 信息
func MotdJava(host string) (MotdJavaInfo, error) {
	var info MotdJavaInfo

	if host == "" {
		info.Status = "offline"
		return info, nil
	}

	address, port, err := resolveMinecraftSRV(host)
	if err != nil {
		info.Status = "offline"
		return info, err
	}

	fullAddr := fmt.Sprintf("%s:%d", address, port)
	timeout := 5 * time.Second
	deadline := time.Now().Add(timeout)

	start := time.Now().UnixMilli()
	conn, err := net.DialTimeout("tcp", fullAddr, timeout)
	if err != nil {
		info.Status = "offline"
		return info, err
	}
	defer conn.Close()

	if err := conn.SetDeadline(deadline); err != nil {
		info.Status = "offline"
		return info, err
	}

	// 构造握手包 - 使用兼容性较好的协议版本进行握手
	protocolVersion := getProtocolForHandshake()
	var buf bytes.Buffer
	buf.WriteByte(0x00)                                // Packet ID = 0 (handshake)
	putVarInt(&buf, protocolVersion)                   // Protocol version - 用于握手
	putVarInt(&buf, int32(len(address)))               // Address length
	buf.WriteString(address)                           // Address
	binary.Write(&buf, binary.BigEndian, uint16(port)) // Port
	putVarInt(&buf, 1)                                 // Next state = status

	var out bytes.Buffer
	putVarInt(&out, int32(buf.Len()))
	out.Write(buf.Bytes())

	// 发送握手 + 状态请求
	if _, err := conn.Write(out.Bytes()); err != nil {
		info.Status = "offline"
		return info, err
	}
	if _, err := conn.Write([]byte{0x01, 0x00}); err != nil {
		info.Status = "offline"
		return info, err
	}

	reader := bufio.NewReader(conn)
	end := time.Now().UnixMilli()

	// 读取响应数据包
	if _, err := binary.ReadUvarint(reader); err != nil {
		info.Status = "offline"
		return info, err
	}
	packetID, err := binary.ReadUvarint(reader)
	if err != nil || packetID != 0 {
		info.Status = "offline"
		return info, fmt.Errorf("invalid packet ID %d", packetID)
	}

	length, err := binary.ReadUvarint(reader)
	if err != nil {
		info.Status = "offline"
		return info, err
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(reader, payload); err != nil {
		info.Status = "offline"
		return info, err
	}

	var resp motdJavaJSON
	if err := json.Unmarshal(payload, &resp); err != nil {
		info.Status = "offline"
		return info, err
	}

	// 解析 MOTD 描述
	var motdText, motdHtml string

	// 尝试解析为组件格式
	var comp MinecraftComponent
	if err := json.Unmarshal(resp.Description, &comp); err == nil {
		motdText, motdHtml = parseMotdComponent(comp)
	} else {
		// 尝试解析为简单字符串
		var simpleText string
		if err := json.Unmarshal(resp.Description, &simpleText); err == nil {
			// 检查是否包含传统格式代码
			if strings.Contains(simpleText, "§") {
				motdText, motdHtml = parseLegacyMotd(simpleText)
			} else {
				motdText = simpleText
				motdHtml = strings.ReplaceAll(simpleText, "&", "&amp;")
				motdHtml = strings.ReplaceAll(motdHtml, "<", "&lt;")
				motdHtml = strings.ReplaceAll(motdHtml, ">", "&gt;")
			}
		} else {
			// 如果都无法解析，使用原始JSON字符串
			motdText = string(resp.Description)
			motdHtml = strings.ReplaceAll(motdText, "&", "&amp;")
			motdHtml = strings.ReplaceAll(motdHtml, "<", "&lt;")
			motdHtml = strings.ReplaceAll(motdHtml, ">", "&gt;")
		}
	}

	info.Status = "online"
	info.Host = fullAddr
	info.Motd = motdText
	info.MotdHtml = motdHtml
	info.Agreement = resp.Version.Protocol // 这里使用服务器返回的实际协议版本
	info.Version = resp.Version.Name
	info.Online = resp.Players.Online
	info.Max = resp.Players.Max
	info.Sample = resp.Players.Sample
	info.Favicon = resp.Favicon
	info.Delay = end - start

	return info, nil
}

// putVarInt 向缓冲区写入 VarInt 格式的整数
func putVarInt(buf *bytes.Buffer, value int32) {
	bytesBuf := make([]byte, binary.MaxVarintLen32)
	written := binary.PutUvarint(bytesBuf, uint64(value))
	buf.Write(bytesBuf[:written])
}
