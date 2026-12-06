package utils

import (
	"net"
	"net/netip"

	"github.com/gin-gonic/gin"
)

// 默认白名单：本机与容器内探测，跳过限流但不跳过认证。
var defaultWhitelist = []string{"127.0.0.1", "::1", "::ffff:127.0.0.1"}

// RealClientIP 取真实客户端 IP。
// 当前没有反向代理，只认 RemoteAddr；以后上反代时，在这里按可信 CIDR
// 决定是否读 X-Forwarded-For，否则所有人会共用反代 IP 互相限流。
func RealClientIP(c *gin.Context) string {
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil || host == "" {
		return c.ClientIP()
	}
	return host
}

// LimitKey 把 IP 归一成限流 key。
// IPv4 原样；IPv6 聚合成 /64 前缀——同一个 IPv6 用户通常能拿到整个 /64，
// 不聚合的话换个地址就能绕过限流。
func LimitKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	addr = addr.Unmap()
	if addr.Is6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}

// IsWhitelisted 判断该 IP 是否跳过限流。传空列表时用默认白名单。
func IsWhitelisted(ip string, list []string) bool {
	if len(list) == 0 {
		list = defaultWhitelist
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, item := range list {
		// 白名单项可能写成 CIDR
		if prefix, err := netip.ParsePrefix(item); err == nil {
			if prefix.Contains(addr) {
				return true
			}
			continue
		}
		if a, err := netip.ParseAddr(item); err == nil && a.Unmap() == addr {
			return true
		}
	}
	return false
}
