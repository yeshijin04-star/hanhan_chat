package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"kama_chat_server/internal/dao"
	"kama_chat_server/internal/dto/internal_msg"
	"kama_chat_server/internal/dto/request"
	"kama_chat_server/internal/dto/respond"
	"kama_chat_server/internal/model"
	"kama_chat_server/pkg/enum/message/message_status_enum"
	"kama_chat_server/pkg/util/file"
	"kama_chat_server/pkg/util/random"
	"kama_chat_server/pkg/zlog"
)

type AVHandler struct{}

func (h *AVHandler) Handle(req *request.ChatMessageRequest, dispatcher MessageDispatcher) error {
	var avData request.AVData
	if err := json.Unmarshal([]byte(req.AVdata), &avData); err != nil {
		zlog.Error(err.Error())
		// 即使解析失败也继续吗？原逻辑是 Log Error 然后继续。
		// 但如果 AVData 解析失败，后面的逻辑可能也会有问题。
		// 这里的 err 只是打印，后面继续用了 avData (如果是空值)。
	}

	message := model.Message{
		Uuid:       fmt.Sprintf("M%s", random.GetNowAndLenRandomString(11)),
		SessionId:  req.SessionId,
		Type:       req.Type,
		Content:    "",
		Url:        "",
		SendId:     req.SendId,
		SendName:   req.SendName,
		SendAvatar: req.SendAvatar,
		ReceiveId:  req.ReceiveId,
		FileSize:   "",
		FileType:   "",
		FileName:   "",
		Status:     message_status_enum.Unsent,
		CreatedAt:  time.Now(),
		AVdata:     req.AVdata,
	}

	// 特定信令存库
	if avData.MessageId == "PROXY" && (avData.Type == "start_call" || avData.Type == "receive_call" || avData.Type == "reject_call") {
		// 对SendAvatar去除前面/static之前的所有内容，防止ip前缀引入
		message.SendAvatar = file.NormalizePath(message.SendAvatar)
		if res := dao.GormDB.Create(&message); res.Error != nil {
			zlog.Error(res.Error.Error())
		}
	}

	if message.ReceiveId[0] == 'U' { // 发送给User
		messageRsp := respond.AVMessageRespond{
			SendId:     message.SendId,
			SendName:   message.SendName,
			SendAvatar: message.SendAvatar,
			ReceiveId:  message.ReceiveId,
			Type:       message.Type,
			Content:    message.Content,
			Url:        message.Url,
			FileSize:   message.FileSize,
			FileName:   message.FileName,
			FileType:   message.FileType,
			CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
			AVdata:     message.AVdata,
		}
		jsonMessage, err := json.Marshal(messageRsp)
		if err != nil {
			zlog.Error(err.Error())
			return err
		}
		log.Println("返回的消息为：", messageRsp)
		
		messageBack := &internal_msg.MessageBack{
			Message: jsonMessage,
			Uuid:    message.Uuid,
		}

		// 发送给接收方
		dispatcher.DispatchToUser(message.ReceiveId, messageBack)

		// 通话这不能回显，发回去的话就会出现两个start_call。
		// 所以不调用 DispatchToUser(Sender)
	}
	return nil
}
