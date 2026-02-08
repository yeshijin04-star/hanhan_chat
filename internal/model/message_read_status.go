package model

import "time"

// MessageReadStatus 消息已读状态表
// 记录某条消息被哪个用户读了
type MessageReadStatus struct {
	MessageUUID string    `gorm:"column:message_uuid;type:char(32);primaryKey;comment:消息UUID"`
	UserID      string    `gorm:"column:user_id;type:char(20);primaryKey;comment:读取者ID"`
	ReadAt      time.Time `gorm:"column:read_at;comment:读取时间"`
}

func (MessageReadStatus) TableName() string {
	return "message_read_status"
}
