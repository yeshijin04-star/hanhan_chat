package file

import (
	"strings"
)

// NormalizePath 规范化文件路径，去除 /static 之前的内容（例如 IP 地址前缀）
// 使得路径变为相对路径，方便存储和统一处理
func NormalizePath(path string) string {
	index := strings.Index(path, "/static")
	if index != -1 {
		return path[index:]
	}
	return path
}
