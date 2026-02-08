package handler

import (
	"kama_chat_server/pkg/enum/message/message_type_enum"
)

// GetHandler 根据消息类型返回对应的处理策略
func GetHandler(msgType int8) MessageHandler {
	switch msgType {
	case message_type_enum.Text:
		return &TextHandler{}
	case message_type_enum.File:
		return &FileHandler{}
	case message_type_enum.Voice:
		return &VoiceHandler{}
	case message_type_enum.AudioOrVideo:
		return &AVHandler{}
	default:
		return nil
	}
}
