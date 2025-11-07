package entity

// MessageTemplate is the golang structure for table message_template.
type MessageTemplate struct {
	MessageId           string `json:"message_id"            ` // 模板编号
	MessageCode         string `json:"message_code"          ` // 模板编码
	MessageName         string `json:"message_name"          ` // 模板名称
	MessageEmailTitle   string `json:"message_email_title"   ` // 邮件标题
	MessageEmailContent string `json:"message_email_content" ` // 邮件内容
	MessageContent      string `json:"message_content"       ` // 站内消息
	MessageSms          string `json:"message_sms"           ` // 短信内容
	MessageApp          string `json:"message_app"           ` // APP内容
	MessageType         uint   `json:"message_type"          ` // 消息类型(ENUM):1-用户;2-商家;3-平台;
	MessageEnable       bool   `json:"message_enable"        ` // 站内通知(BOOL):0-禁用;1-启用
	MessageSmsEnable    bool   `json:"message_sms_enable"    ` // 短息通知(BOOL):0-禁用;1-启用
	MessageEmailEnable  bool   `json:"message_email_enable"  ` // 邮件通知(BOOL):0-禁用;1-启用
	MessageWechatEnable bool   `json:"message_wechat_enable" ` // 微信通知(BOOL):0-禁用;1-启用
	MessageXcxEnable    bool   `json:"message_xcx_enable"    ` // 小程序通知(BOOL):0-禁用;1-启用
	MessageAppEnable    bool   `json:"message_app_enable"    ` // APP推送(BOOL):0-禁用;1-启用
	MessageSmsForce     bool   `json:"message_sms_force"     ` // 手机短信(BOOL):0-不强制;1-强制
	MessageEmailForce   bool   `json:"message_email_force"   ` // 邮件(BOOL):0-不强制;1-强制
	MessageAppForce     bool   `json:"message_app_force"     ` // APP(BOOL):0-不强制;1-强制
	MessageForce        bool   `json:"message_force"         ` // 站内信(BOOL):0-不强制;1-强制
	MessageCategory     uint   `json:"message_category"      ` // 消息分组(ENUM):0-默认消息;1-公告消息;2-订单消息;3-商品消息;4-余额卡券;5-服务消息
	MessageOrder        uint   `json:"message_order"         ` // 消息排序
	MessageTplId        string `json:"message_tpl_id"        ` // 模板编号
}
