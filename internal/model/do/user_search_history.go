package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserSearchHistory is the golang structure of table shop_user_search_history for DAO operations like Where/Data.
type UserSearchHistory struct {
	g.Meta          `orm:"table:shop_user_search_history, do:true"`
	SearchId        interface{} // md5.userid.keyword
	SearchKeyword   interface{} // 搜索关键词
	SearchCharIndex interface{} // 拼音索引
	SearchNums      interface{} // 搜索次数
	UserId          interface{} // 搜索用户
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 跟新时间
	Version         interface{} // 乐观锁
}

type UserSearchHistoryListInput struct {
	ml.BaseList
	Where UserSearchHistory // 查询条件
}

type UserSearchHistoryListOutput struct {
	Items   []*entity.UserSearchHistory // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}

type UserSearchHistoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
