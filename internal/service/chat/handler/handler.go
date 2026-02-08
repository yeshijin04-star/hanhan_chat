package handler

import (
	"kama_chat_server/internal/dto/internal_msg"
	"kama_chat_server/internal/dto/request"
)

// MessageDispatcher 定义消息分发行为
type MessageDispatcher interface {
	// DispatchToUser 发送消息给指定用户
	DispatchToUser(userId string, msg *internal_msg.MessageBack)
	
	// DispatchToGroup 发送消息给群组 (需要自行处理遍历逻辑，或者提供帮助方法)
	// 在原逻辑中，server 负责遍历群成员并发送。
	// 为了保持 Handler 纯粹，Handler 应该只负责业务逻辑，分发逻辑由 Dispatcher 实现。
	// 但原代码中，群成员列表是从 DB 获取的，如果在 Handler 中获取，Handler 就需要访问 DB。
	// 原代码逻辑：
	// 1. 获取群成员
	// 2. 遍历成员
	// 3. 如果在线 -> 发送
	
	// 我们可以在 Handler 中完成 DB 查询，然后调用 Dispatcher 发送给每个成员。
	// 这样 Dispatcher 只需要 DispatchToUser 即可。
	// 但是为了性能，也许 Dispatcher 可以优化？
	// 让我们保持 Dispatcher 简单，只负责 DispatchToUser。
	// 群组逻辑在 Handler 中处理（遍历成员 -> DispatchToUser）。
	// 这样 Handler 需要访问 DB。这是合理的。
}

// MessageHandler 定义消息处理策略
type MessageHandler interface {
	Handle(req *request.ChatMessageRequest, dispatcher MessageDispatcher) error
}
