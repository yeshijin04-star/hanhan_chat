package v1

import (
	"github.com/gin-gonic/gin"
	"kama_chat_server/internal/config"
	"kama_chat_server/pkg/zlog"
	"net/url"
	"os"
	"path/filepath"
)

// DownloadFile 处理文件下载请求，强制浏览器下载文件
func DownloadFile(c *gin.Context) {
	filename := c.Query("filename")
	if filename == "" {
		c.JSON(400, gin.H{"code": 400, "message": "filename is required"})
		return
	}

	// 构造文件路径
	// 假设 filename 是相对路径，例如 "static/files/xxx.png" 或者只是文件名 "xxx.png"
	// 这里需要根据 filename 的格式来处理。
	// 如果 filename 是 "static/files/xxx.png"，我们需要提取出文件名，或者直接使用路径。
	// 但实际上，filename 可能是 "屏幕截图 2025-12-23 170840.png"
	// 我们的文件存储在 config.GetConfig().StaticFilePath
	
	// 注意：前端传来的 filename 可能是 URL 编码的，或者是直接的文件名。
	// 如果前端传的是 file_name 字段，它就是纯文件名。
	
	// 安全检查：防止路径遍历攻击
	filename = filepath.Base(filename)
	
	filePath := filepath.Join(config.GetConfig().StaticFilePath, filename)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		zlog.Error("File not found: " + filePath)
		c.JSON(404, gin.H{"code": 404, "message": "File not found"})
		return
	}

	// 对文件名进行 URL 编码，以处理中文和特殊字符
	encodedFilename := url.QueryEscape(filename)

	// 设置 Content-Disposition 头，强制下载
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+encodedFilename)
	c.Header("Content-Type", "application/octet-stream")
	
	// 发送文件
	c.File(filePath)
}
