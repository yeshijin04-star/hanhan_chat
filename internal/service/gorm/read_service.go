package gorm

import (
	"encoding/json"
	"fmt"
	"time"

	"kama_chat_server/internal/dao"
	"kama_chat_server/internal/dto/internal_msg"
	"kama_chat_server/internal/model"
	"kama_chat_server/internal/service/chat"
	myredis "kama_chat_server/internal/service/redis"
	"kama_chat_server/pkg/constants"
	"kama_chat_server/pkg/enum/message/message_type_enum"
	"kama_chat_server/pkg/zlog"

	"gorm.io/gorm/clause"
)

type readService struct{}

var ReadService = new(readService)

// MarkRead 标记已读
func (s *readService) MarkRead(sessionId, userId, lastMsgUUID string) (string, int) {
	// 1. 获取最后一条消息的时间，用于确定已读范围
	var msg model.Message
	if err := dao.GormDB.Where("uuid = ?", lastMsgUUID).First(&msg).Error; err != nil {
		zlog.Error("Find last message error: " + err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 2. 写入 Redis (Key: chat:read:{session_id}:{user_id})
	// 注意：这里的 session_id 是调用方传来的，即 Reader 的会话 ID。
	// 在 GetMessageList 中，如果对方查看已读状态，对方使用的是对方的 session_id，或者是基于 user pair 的 key。
	// 为了统一，建议 Redis Key 使用 User Pair，而不是 Session ID，因为 Session ID 是单向的。
	// 但是 User Pair 需要排序 (min_max) 才能唯一。
	// 或者，我们可以存两份？或者约定 Key 格式。
	// 原始方案建议: chat:read:{session_id}:{user_id}
	// 如果 B 读了，Key 是 chat:read:S2:B。
	// A 获取历史记录时，A 只有 S1。A 不知道 S2。
	// 所以 A 无法通过 chat:read:S2:B 获取 B 的已读状态。
	//
	// 修正 Redis Key 策略: chat:read_status:{reader_id}:{chatter_id}
	// 这样 A (Chatter) 想知道 B (Reader) 读到了哪里，A 查 chat:read_status:B:A。
	//
	// 我们需要知道 Chatter ID (A)。
	// 通过 SessionID (S2) -> ReceiveId (A)。

	var session model.Session
	if err := dao.GormDB.Where("uuid = ?", sessionId).First(&session).Error; err != nil {
		zlog.Error("Find session error: " + err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	chatterId := session.ReceiveId // 对于 B 来说，ReceiveId 是 A
	if session.SendId != userId {
		// 异常情况，session send_id 不是 user_id
		// 可能 session 是反向的？但在 OpenSession 逻辑里，SendId 是发起方（Owner）。
		// 如果 session.ReceiveId == userId，那 chatterId = session.SendId
		if session.ReceiveId == userId {
			chatterId = session.SendId
		} else {
			// 既不是 SendId 也不是 ReceiveId
			zlog.Error("User is not in this session")
			return "User is not in this session", -1
		}
	}

	readAt := msg.CreatedAt

	// Key: chat:read_status:{reader_id}:{chatter_id}
	// 含义: reader_id 在与 chatter_id 的聊天中，读到了 readAt
	redisKey := fmt.Sprintf("chat:read_status:%s:%s", userId, chatterId)

	// 存 UnixMicro 方便比较
	if err := myredis.SetKeyEx(redisKey, fmt.Sprintf("%d", readAt.UnixMicro()), 0); err != nil {
		zlog.Error(err.Error())
	}

	// 3. 异步落库
	go s.asyncMarkRead(userId, chatterId, readAt)

	// 4. 推送 WebSocket 回执给 Chatter (A)
	s.pushReadReceipt(chatterId, userId, lastMsgUUID, sessionId) // 这里的 sessionId 传给前端参考，虽然后端已处理逻辑

	return "ok", 0
}

func (s *readService) asyncMarkRead(readerId, chatterId string, readAt time.Time) {
	// 找出所有由 Chatter 发送给 Reader 的，且时间 <= readAt 的未标记消息
	// 这里我们简单处理：找出所有满足条件的消息，尝试插入 message_read_status
	// 利用 IGNORE (OnConflict DoNothing) 避免重复

	var msgs []model.Message
	// SendId = Chatter (A), ReceiveId = Reader (B)
	if err := dao.GormDB.Where("send_id = ? AND receive_id = ? AND created_at <= ?", chatterId, readerId, readAt).Find(&msgs).Error; err != nil {
		zlog.Error(err.Error())
		return
	}

	if len(msgs) == 0 {
		return
	}

	var records []model.MessageReadStatus
	now := time.Now()
	for _, m := range msgs {
		records = append(records, model.MessageReadStatus{
			MessageUUID: m.Uuid,
			UserID:      readerId,
			ReadAt:      now,
		})
	}

	if len(records) > 0 {
		// 分批插入防止过多？一般一次 MarkRead 不会太多，除非第一次打开很久的聊天。
		if err := dao.GormDB.Clauses(clause.OnConflict{DoNothing: true}).Create(&records).Error; err != nil {
			zlog.Error(err.Error())
		}
	}
}

func (s *readService) pushReadReceipt(targetUserId, readerId, lastMsgUUID, sessionId string) {
	// 构造回执消息
	receipt := map[string]interface{}{
		"type":       message_type_enum.ReadReceipt,
		"session_id": sessionId, // 保持原样，或者不传
		"user_id":    readerId,  // 谁读了
		"read_up_to": lastMsgUUID,
	}
	jsonBytes, _ := json.Marshal(receipt)

	msgBack := &internal_msg.MessageBack{
		Message: jsonBytes,
		Uuid:    "",
	}

	if chat.ChatServer != nil {
		chat.ChatServer.DispatchToUser(targetUserId, msgBack)
	}
}
