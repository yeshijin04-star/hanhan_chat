package v1

import (
	"github.com/gin-gonic/gin"
	"kama_chat_server/internal/dto/request"
	"kama_chat_server/internal/service/gorm"
	"kama_chat_server/pkg/constants"
	"kama_chat_server/pkg/zlog"
	"net/http"
)

// MarkRead 标记已读
func MarkRead(c *gin.Context) {
	var req request.MarkReadReq
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := gorm.ReadService.MarkRead(req.SessionID, req.UserID, req.LastMessageUUID)
	JsonBack(c, message, ret, nil)
}
