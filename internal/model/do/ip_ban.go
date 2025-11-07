package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// IpBan is the golang structure of table sys_ip_ban for DAO operations like Where/Data.
type IpBan struct {
	g.Meta         `orm:"table:sys_ip_ban, do:true"`
	BanIp          interface{} // IP
	BanReason      interface{} // 原因
	BanUnlockTime  interface{} // 解锁时间
	BanLockTime    interface{} // 锁定时间
	BanAutorelease interface{} // 自动打开(BOOL):1-自动解锁; 0-人工解锁
	BanStatus      interface{} // 锁定状态(ENUM):1-锁定中; 2-已解锁
	BanType        interface{} // 锁定类型(ENUM):1-禁止访问; 2-禁止注册
}

type IpBanListInput struct {
	ml.BaseList
	Where IpBan // 查询条件
}

type IpBanListOutput struct {
	Items   []*entity.IpBan // 列表
	Page    int             // 分页号码
	Total   int             // 总页数
	Records int             // 数据总数
	Size    int             // 单页数量
}

type IpBanListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
