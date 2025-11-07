package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserMessage is the golang structure of table account_user_message for DAO operations like Where/Data.
type UserMessage struct {
	g.Meta            `orm:"table:account_user_message, do:true"`
	MessageId         interface{} // 消息编号
	MessageParentId   interface{} // 上级编号
	UserId            interface{} // 所属用户:发送者或者接收者，如果message_kind=1则为当前用户发送的消息。
	UserNickname      interface{} // 用户昵称
	MessageKind       interface{} // 消息种类(ENUM):1-发送消息;2-接收消息
	UserOtherId       interface{} // 相关用户:发送者或者接收者
	UserOtherNickname interface{} // 相关昵称:发送者或者接收者
	MessageTitle      interface{} // 消息标题
	MessageContent    interface{} // 消息内容
	MessageTime       interface{} // 发送时间
	MessageIsRead     interface{} // 是否读取(BOOL):0-未读;1-已读
	MessageIsDelete   interface{} // 是否删除(BOOL):0-正常状态;1-删除状态
	MessageType       interface{} // 消息类型(ENUM):1-系统消息;2-用户消息
	MessageCat        interface{} // 消息类型(ENUM):text-文本消息;img-图片消息;video-视频消息;file:文件;location:位置;redpack:红包
	MessageDataType   interface{} // 消息分类(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息
	MessageDataId     interface{} // 消息数据:商品编号|订单编号
	MessageLength     interface{} // 消息长度
	MessageW          interface{} // 图片宽度
	MessageH          interface{} // 图片高度
}

type UserMessageListInput struct {
	ml.BaseList
	Where UserMessage // 查询条件
}

type UserMessageListOutput struct {
	Items   []*entity.UserMessage // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type UserMessageListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
