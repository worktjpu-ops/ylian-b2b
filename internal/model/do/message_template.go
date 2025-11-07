package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// MessageTemplate is the golang structure of table sys_message_template for DAO operations like Where/Data.
type MessageTemplate struct {
	g.Meta              `orm:"table:sys_message_template, do:true"`
	MessageId           interface{} // 模板编号
	MessageCode         interface{} // 模板编码
	MessageName         interface{} // 模板名称
	MessageEmailTitle   interface{} // 邮件标题
	MessageEmailContent interface{} // 邮件内容
	MessageContent      interface{} // 站内消息
	MessageSms          interface{} // 短信内容
	MessageApp          interface{} // APP内容
	MessageType         interface{} // 消息类型(ENUM):1-用户;2-商家;3-平台;
	MessageEnable       interface{} // 站内通知(BOOL):0-禁用;1-启用
	MessageSmsEnable    interface{} // 短息通知(BOOL):0-禁用;1-启用
	MessageEmailEnable  interface{} // 邮件通知(BOOL):0-禁用;1-启用
	MessageWechatEnable interface{} // 微信通知(BOOL):0-禁用;1-启用
	MessageXcxEnable    interface{} // 小程序通知(BOOL):0-禁用;1-启用
	MessageAppEnable    interface{} // APP推送(BOOL):0-禁用;1-启用
	MessageSmsForce     interface{} // 手机短信(BOOL):0-不强制;1-强制
	MessageEmailForce   interface{} // 邮件(BOOL):0-不强制;1-强制
	MessageAppForce     interface{} // APP(BOOL):0-不强制;1-强制
	MessageForce        interface{} // 站内信(BOOL):0-不强制;1-强制
	MessageCategory     interface{} // 消息分组(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息
	MessageOrder        interface{} // 消息排序
	MessageTplId        interface{} // 模板编号
}

type MessageTemplateListInput struct {
	ml.BaseList
	Where MessageTemplate // 查询条件
}

type MessageTemplateListOutput struct {
	Items   []*entity.MessageTemplate // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

type MessageTemplateListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
