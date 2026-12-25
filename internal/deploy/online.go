package deploy

import (
	"errors"
	"net/http"
	"time"

	"sbts/internal/config"
)

// 只访问经校验的回环地址，不走环境代理、不重定向，不在报错中包含链接。
func checkSubscription(s config.Subscription) error {
	if err := s.Validate(); err != nil {
		return err
	}
	transport := &http.Transport{DisableKeepAlives: true}
	client := http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Head("http://" + s.LocalAddress() + "/sub/" + s.Token + "/singbox")
	if err != nil {
		return errors.New("订阅回环请求失败，请检查订阅服务日志")
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
		return errors.New("订阅鉴权或 sing-box 格式渲染失败")
	}
	return nil
}
