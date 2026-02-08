package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"kama_chat_server/internal/dao"
	"kama_chat_server/internal/dto/internal_msg"
	"kama_chat_server/internal/dto/request"
	"kama_chat_server/internal/dto/respond"
	"kama_chat_server/internal/model"
	myredis "kama_chat_server/internal/service/redis"
	"kama_chat_server/pkg/constants"
	"kama_chat_server/pkg/enum/message/message_status_enum"
	"kama_chat_server/pkg/util/file"
	"kama_chat_server/pkg/util/random"
	"kama_chat_server/pkg/zlog"

	"github.com/go-redis/redis/v8"
)

type FileHandler struct{}

func (h *FileHandler) Handle(req *request.ChatMessageRequest, dispatcher MessageDispatcher) error {
	// 存message
	message := model.Message{
		Uuid:       fmt.Sprintf("M%s", random.GetNowAndLenRandomString(11)),
		SessionId:  req.SessionId,
		Type:       req.Type,
		Content:    "", // File message has no content text
		Url:        req.Url,
		SendId:     req.SendId,
		SendName:   req.SendName,
		SendAvatar: req.SendAvatar,
		ReceiveId:  req.ReceiveId,
		FileSize:   req.FileSize,
		FileType:   req.FileType,
		FileName:   req.FileName,
		Status:     message_status_enum.Unsent,
		CreatedAt:  time.Now(),
		AVdata:     "",
	}
	// 对SendAvatar去除前面/static之前的所有内容，防止ip前缀引入
	message.SendAvatar = file.NormalizePath(message.SendAvatar)
	if res := dao.GormDB.Create(&message); res.Error != nil {
		zlog.Error(res.Error.Error())
	}

	if message.ReceiveId[0] == 'U' { // 发送给User
		messageRsp := respond.GetMessageListRespond{
			Uuid:       message.Uuid,
			SendId:     message.SendId,
			SendName:   message.SendName,
			SendAvatar: req.SendAvatar,
			ReceiveId:  message.ReceiveId,
			Type:       message.Type,
			Content:    message.Content,
			Url:        message.Url,
			FileSize:   message.FileSize,
			FileName:   message.FileName,
			FileType:   message.FileType,
			CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		jsonMessage, err := json.Marshal(messageRsp)
		if err != nil {
			zlog.Error(err.Error())
			return err
		}
		log.Println("返回的消息为：", messageRsp, "序列化后为：", jsonMessage)

		messageBack := &internal_msg.MessageBack{
			Message: jsonMessage,
			Uuid:    message.Uuid,
		}

		// 发送给接收方
		dispatcher.DispatchToUser(message.ReceiveId, messageBack)

		// 发送给发送方 (回显)
		dispatcher.DispatchToUser(message.SendId, messageBack)

		// redis
		var rspString string
		rspString, err = myredis.GetKeyNilIsErr("message_list_" + message.SendId + "_" + message.ReceiveId)
		if err == nil {
			var rsp []respond.GetMessageListRespond
			if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
				zlog.Error(err.Error())
			}
			rsp = append(rsp, messageRsp)
			rspByte, err := json.Marshal(rsp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := myredis.SetKeyEx("message_list_"+message.SendId+"_"+message.ReceiveId, string(rspByte), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}
		} else {
			if !errors.Is(err, redis.Nil) {
				zlog.Error(err.Error())
			}
		}

	} else if message.ReceiveId[0] == 'G' { // 发送给Group
		messageRsp := respond.GetGroupMessageListRespond{
			SendId:     message.SendId,
			SendName:   message.SendName,
			SendAvatar: req.SendAvatar,
			ReceiveId:  message.ReceiveId,
			Type:       message.Type,
			Content:    message.Content,
			Url:        message.Url,
			FileSize:   message.FileSize,
			FileName:   message.FileName,
			FileType:   message.FileType,
			CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		jsonMessage, err := json.Marshal(messageRsp)
		if err != nil {
			zlog.Error(err.Error())
			return err
		}
		log.Println("返回的消息为：", messageRsp, "序列化后为：", jsonMessage)

		messageBack := &internal_msg.MessageBack{
			Message: jsonMessage,
			Uuid:    message.Uuid,
		}

		var group model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", message.ReceiveId).First(&group); res.Error != nil {
			zlog.Error(res.Error.Error())
		}
		var members []string
		if err := json.Unmarshal(group.Members, &members); err != nil {
			zlog.Error(err.Error())
		}

		// 遍历群成员发送
		for _, member := range members {
			dispatcher.DispatchToUser(member, messageBack)
		}

		// redis
		var rspString string
		rspString, err = myredis.GetKeyNilIsErr("group_messagelist_" + message.ReceiveId)
		if err == nil {
			var rsp []respond.GetGroupMessageListRespond
			if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
				zlog.Error(err.Error())
			}
			rsp = append(rsp, messageRsp)
			rspByte, err := json.Marshal(rsp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := myredis.SetKeyEx("group_messagelist_"+message.ReceiveId, string(rspByte), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}
		} else {
			if !errors.Is(err, redis.Nil) {
				zlog.Error(err.Error())
			}
		}
	}
	return nil
}
