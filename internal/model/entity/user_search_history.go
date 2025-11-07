package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSearchHistory is the golang structure for table user_search_history.
type UserSearchHistory struct {
	SearchId        string      `json:"search_id"         `               // md5.userid.keyword
	SearchKeyword   string      `json:"search_keyword"    `               // 搜索关键词
	SearchCharIndex string      `json:"search_char_index" `               // 拼音索引
	SearchNums      uint        `json:"search_nums"       `               // 搜索次数
	UserId          uint        `json:"user_id"           `               // 搜索用户
	CreatedAt       *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 跟新时间
	Version         uint        `json:"version"           `               // 乐观锁
}
