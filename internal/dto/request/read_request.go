package request

type MarkReadReq struct {
	SessionID       string `json:"session_id" binding:"required"`
	UserID          string `json:"user_id" binding:"required"`
	LastMessageUUID string `json:"last_message_uuid" binding:"required"`
}
