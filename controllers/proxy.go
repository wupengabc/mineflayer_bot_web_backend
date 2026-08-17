package controllers

import (
	"api_server/models"
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
)

type ProxyController struct {
	beego.Controller
	proxy *httputil.ReverseProxy
}

// Prepare 在每次请求之前执行
func (c *ProxyController) Prepare() {
	c.EnableRender = false
	UrlPath := c.Ctx.Request.URL.Path
	trimmed := strings.TrimPrefix(UrlPath, "/api/webViewer/")
	parts := strings.SplitN(trimmed, "/", 2)

	if len(parts) == 0 {
		c.returnError("请求参数错误")
		return
	}

	getBotId := parts[0]
	setBotId := c.GetSession("botid")
	if setBotId == nil {
		c.returnError("错误的预览方式")
		return
	}

	intGetBotId, err := strconv.Atoi(getBotId)
	if err != nil {
		c.returnError("请求参数错误")
		return
	}

	if intGetBotId != setBotId.(int) {
		c.returnError("错误的预览方式")
		return
	}

	if c.GetSession("serverInfo") == nil {
		c.returnError("服务器错误")
		return
	}

	ServerInfo := c.GetSession("serverInfo").(models.Servers)

	if c.proxy == nil {
		viteURL, err := url.Parse("http://" + ServerInfo.ServerIp + ":" + ServerInfo.ServerPort + "/" + ServerInfo.Key)
		if err != nil {
			c.returnError("服务器配置错误")
			return
		}
		c.proxy = c.createRobustProxy(viteURL)
	}
}

// createRobustProxy 创建一个更健壮的反向代理
func (c *ProxyController) createRobustProxy(target *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)

	// 自定义Transport，增加超时和重试机制
	proxy.Transport = &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			dialer := &net.Dialer{
				Timeout:   10 * time.Second, // 连接超时
				KeepAlive: 30 * time.Second, // 保持连接
			}
			return dialer.DialContext(ctx, network, addr)
		},
		MaxIdleConns:          100,              // 最大空闲连接数
		MaxIdleConnsPerHost:   10,               // 每个主机的最大空闲连接数
		IdleConnTimeout:       90 * time.Second, // 空闲连接超时
		TLSHandshakeTimeout:   10 * time.Second, // TLS握手超时
		ResponseHeaderTimeout: 30 * time.Second, // 响应头超时
	}

	// 自定义错误处理
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		// 记录错误但不让服务崩溃
		log.Printf("Proxy error: %v, URL: %s, Method: %s", err, r.URL.String(), r.Method)

		// 根据错误类型返回不同的状态码
		var statusCode int
		var message string

		if err == context.Canceled {
			statusCode = http.StatusRequestTimeout
			message = "Request timeout"
		} else if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			statusCode = http.StatusGatewayTimeout
			message = "Gateway timeout"
		} else {
			statusCode = http.StatusBadGateway
			message = "Service temporarily unavailable"
		}

		w.WriteHeader(statusCode)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fmt.Sprintf(`{"status":"error","message":"%s"}`, message)))
	}

	// 修改请求
	proxy.ModifyResponse = func(resp *http.Response) error {
		// 添加一些安全头
		resp.Header.Set("X-Proxy-By", "API-Server")
		return nil
	}

	return proxy
}

// returnError 统一的错误返回方法
func (c *ProxyController) returnError(message string) {
	c.Data["json"] = map[string]interface{}{
		"status":  "error",
		"message": message,
	}
	if err := c.ServeJSON(); err != nil {
		log.Printf("Error serving JSON: %v", err)
	}
}

// Get 处理 GET 请求
func (c *ProxyController) Get() {
	c.handleProxyRequest()
}

// Post 处理 POST 请求
func (c *ProxyController) Post() {
	c.handleProxyRequest()
}

// Put 处理 PUT 请求
func (c *ProxyController) Put() {
	c.handleProxyRequest()
}

// Delete 处理 DELETE 请求
func (c *ProxyController) Delete() {
	c.handleProxyRequest()
}

// Options 处理 OPTIONS 请求
func (c *ProxyController) Options() {
	c.handleProxyRequest()
}

// handleProxyRequest 统一处理代理请求
func (c *ProxyController) handleProxyRequest() {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("Panic in proxy handler: %v", err)
			c.Ctx.Output.SetStatus(http.StatusInternalServerError)
			if writeErr := c.Ctx.Output.Body([]byte(`{"status":"error","message":"Internal Server Error"}`)); writeErr != nil {
				log.Printf("Error writing error response: %v", writeErr)
			}
		}
	}()

	if c.proxy == nil {
		c.Ctx.Output.SetStatus(http.StatusInternalServerError)
		if err := c.Ctx.Output.Body([]byte(`{"status":"error","message":"Proxy not initialized"}`)); err != nil {
			log.Printf("Error writing response: %v", err)
		}
		return
	}

	// 设置请求超时
	ctx, cancel := context.WithTimeout(c.Ctx.Request.Context(), 60*time.Second)
	defer cancel()

	// 创建带超时的请求
	r := c.Ctx.Request.WithContext(ctx)

	// 添加一些必要的头部信息
	if r.Header.Get("X-Forwarded-For") == "" {
		r.Header.Set("X-Forwarded-For", c.Ctx.Input.IP())
	}
	r.Header.Set("X-Forwarded-Proto", "http")
	r.Header.Set("X-Real-IP", c.Ctx.Input.IP())

	// 执行代理请求
	c.proxy.ServeHTTP(c.Ctx.ResponseWriter, r)
}

// Finish 在请求完成后执行清理工作
func (c *ProxyController) Finish() {
	// 这里可以添加一些清理工作，比如记录访问日志等
}
