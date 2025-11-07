package entity

// UserMessage is the golang structure for table user_message.
type UserMessage struct {
	MessageId         uint   `json:"message_id"          ` // 消息编号
	MessageParentId   uint   `json:"message_parent_id"   ` // 上级编号
	UserId            uint   `json:"user_id"             ` // 所属用户:发送者或者接收者，如果message_kind=1则为当前用户发送的消息。
	UserNickname      string `json:"user_nickname"       ` // 用户昵称
	MessageKind       uint   `json:"message_kind"        ` // 消息种类(ENUM):1-发送消息;2-接收消息
	UserOtherId       uint   `json:"user_other_id"       ` // 相关用户:发送者或者接收者
	UserOtherNickname string `json:"user_other_nickname" ` // 相关昵称:发送者或者接收者
	MessageTitle      string `json:"message_title"       ` // 消息标题
	MessageContent    string `json:"message_content"     ` // 消息内容
	MessageTime       uint64 `json:"message_time"        ` // 发送时间
	MessageIsRead     bool   `json:"message_is_read"     ` // 是否读取(BOOL):0-未读;1-已读
	MessageIsDelete   bool   `json:"message_is_delete"   ` // 是否删除(BOOL):0-正常状态;1-删除状态
	MessageType       uint   `json:"message_type"        ` // 消息类型(ENUM):1-系统消息;2-用户消息
	MessageCat        string `json:"message_cat"         ` // 消息类型(ENUM):text-文本消息;img-图片消息;video-视频消息;file:文件;location:位置;redpack:红包
	MessageDataType   uint   `json:"message_data_type"   ` // 消息分类(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息
	MessageDataId     string `json:"message_data_id"     ` // 消息数据:商品编号|订单编号
	MessageLength     int    `json:"message_length"      ` // 消息长度
	MessageW          uint   `json:"message_w"           ` // 图片宽度
	MessageH          uint   `json:"message_h"           ` // 图片高度
}
