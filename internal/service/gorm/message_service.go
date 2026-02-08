package gorm

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"kama_chat_server/internal/dao"
	"kama_chat_server/internal/dto/respond"
	"kama_chat_server/internal/model"
	myredis "kama_chat_server/internal/service/redis"
	"kama_chat_server/pkg/constants"
	"kama_chat_server/pkg/minio"
	"kama_chat_server/pkg/util/random"
	"kama_chat_server/pkg/zlog"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

type messageService struct {
}

var MessageService = new(messageService)

// GetMessageList 获取聊天记录
func (m *messageService) GetMessageList(userOneId, userTwoId string) (string, []respond.GetMessageListRespond, int) {
	var rsp []respond.GetMessageListRespond
	rspString, err := myredis.GetKeyNilIsErr("message_list_" + userOneId + "_" + userTwoId)
	if err == nil {
		if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
			zlog.Error(err.Error())
		}
	} else {
		if !errors.Is(err, redis.Nil) {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
		// Cache miss
		var messageList []model.Message
		if res := dao.GormDB.Where("(send_id = ? AND receive_id = ?) OR (send_id = ? AND receive_id = ?)", userOneId, userTwoId, userTwoId, userOneId).Order("created_at ASC").Find(&messageList); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
		for _, message := range messageList {
			rsp = append(rsp, respond.GetMessageListRespond{
				Uuid:       message.Uuid,
				SendId:     message.SendId,
				SendName:   message.SendName,
				SendAvatar: message.SendAvatar,
				ReceiveId:  message.ReceiveId,
				Content:    message.Content,
				Url:        message.Url,
				Type:       message.Type,
				FileType:   message.FileType,
				FileName:   message.FileName,
				FileSize:   message.FileSize,
				CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
	}

	// 补充已读状态
	// 获取对方(userTwoId)对我的(userOneId)消息的已读时间
	readTimeStr, err := myredis.GetKeyNilIsErr(fmt.Sprintf("chat:read_status:%s:%s", userTwoId, userOneId))
	var readAt int64 = 0
	if err == nil && readTimeStr != "" {
		readAt, _ = strconv.ParseInt(readTimeStr, 10, 64)
	}

	if readAt > 0 {
		for i := range rsp {
			if rsp[i].SendId == userOneId {
				t, err := time.ParseInLocation("2006-01-02 15:04:05", rsp[i].CreatedAt, time.Local)
				if err == nil && t.UnixMicro() <= readAt {
					rsp[i].IsRead = true
				}
			}
		}
	}

	return "获取聊天记录成功", rsp, 0
}

// GetGroupMessageList 获取群聊消息记录
func (m *messageService) GetGroupMessageList(groupId string) (string, []respond.GetGroupMessageListRespond, int) {
	rspString, err := myredis.GetKeyNilIsErr("group_messagelist_" + groupId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var messageList []model.Message
			if res := dao.GormDB.Where("receive_id = ?", groupId).Order("created_at ASC").Find(&messageList); res.Error != nil {
				zlog.Error(res.Error.Error())
				return constants.SYSTEM_ERROR, nil, -1
			}
			var rspList []respond.GetGroupMessageListRespond
			for _, message := range messageList {
				rsp := respond.GetGroupMessageListRespond{
					SendId:     message.SendId,
					SendName:   message.SendName,
					SendAvatar: message.SendAvatar,
					ReceiveId:  message.ReceiveId,
					Content:    message.Content,
					Url:        message.Url,
					Type:       message.Type,
					FileType:   message.FileType,
					FileName:   message.FileName,
					FileSize:   message.FileSize,
					CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
				}
				rspList = append(rspList, rsp)
			}
			//rspString, err := json.Marshal(rspList)
			//if err != nil {
			//	zlog.Error(err.Error())
			//}
			//if err := myredis.SetKeyEx("group_messagelist_"+groupId, string(rspString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
			//	zlog.Error(err.Error())
			//}
			return "获取聊天记录成功", rspList, 0
		} else {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
	}
	var rsp []respond.GetGroupMessageListRespond
	if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
		zlog.Error(err.Error())
	}
	return "获取聊天记录成功", rsp, 0
}

// UploadAvatar 上传头像
func (m *messageService) UploadAvatar(c *gin.Context) (string, string, int) {
	if err := c.Request.ParseMultipartForm(constants.FILE_MAX_SIZE); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	mForm := c.Request.MultipartForm
	for key, _ := range mForm.File {
		file, fileHeader, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, "", -1
		}
		defer file.Close()
		zlog.Info(fmt.Sprintf("文件名：%s，文件大小：%d", fileHeader.Filename, fileHeader.Size))

		// 1. 获取后缀
		ext := filepath.Ext(fileHeader.Filename)

		// 2. 生成唯一文件名: avatars/时间戳_随机数.ext
		uniqueName := "avatars/" + random.GetNowAndLenRandomString(10) + ext

		// 3. 上传到 MinIO
		url, err := minio.PutObject(uniqueName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))
		if err != nil {
			zlog.Error("Upload avatar to MinIO failed: " + err.Error())
			return constants.SYSTEM_ERROR, "", -1
		}

		zlog.Info("头像上传成功, URL: " + url)
		return "上传成功", url, 0
	}
	return "上传成功", "", 0
}

// UploadFile 上传文件 (Streaming)
func (m *messageService) UploadFile(c *gin.Context) (string, interface{}, int) {
	// 使用 MultipartReader 进行流式读取
	reader, err := c.Request.MultipartReader()
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	var fileList []string

	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}

		// 只处理文件字段
		if part.FileName() == "" {
			continue
		}

		filename := part.FileName()
		zlog.Info("Processing file: " + filename)

		// 生成唯一文件名: files/时间戳_随机数.ext
		ext := filepath.Ext(filename)
		uniqueName := "files/" + random.GetNowAndLenRandomString(10) + ext

		// 由于是流式读取，我们可能不知道确切的大小（part.Header 中可能有 Content-Length，但不一定准）
		// MinIO PutObject 需要大小，如果不知道大小设为 -1，MinIO 会尝试读取直到 EOF (会消耗内存缓冲或临时文件)
		// 这里为了简单，设为 -1
		url, err := minio.PutObject(uniqueName, part, -1, part.Header.Get("Content-Type"))
		if err != nil {
			zlog.Error("Upload file to MinIO failed: " + err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}

		zlog.Info(fmt.Sprintf("文件保存成功: %s, URL: %s", uniqueName, url))

		// 这里返回完整的 URL
		fileList = append(fileList, url)
	}

	if len(fileList) == 0 {
		return "未找到上传文件", nil, -1
	}

	return "上传成功", fileList, 0
}
