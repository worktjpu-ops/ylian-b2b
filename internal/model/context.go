package model

import (
	"yinglianai.com/internal/model/entity"
)

type Context struct {
	User      *ContextUser // User in context.
	Tx        int
	CacheKeys []string
}

type ContextUser struct {
	UserId       uint   // User ID.
	UserAccount  string // User Account.
	UserNickname string // User Nickname.
	UserSalt     string // User Salt .
	UserType     string // User Salt .

	RoleId     []int64                            // 角色编号  0-用户;2-商家;3-门店;9-平台;
	Roles      []*entity.StoreRole                // 角色列表
	UserRoleMp map[uint][]*entity.UserRoleCompany // 用户所有角色，按照店铺分组

	StoreId      uint                       // 店铺编号
	StoreType    StoreTypeEnum              // 店铺类型
	StoreGroupId int64                      // 集团组织编号
	StoreMp      map[uint]*entity.StoreBase // 用户所有店铺

	ChainId  uint // 门店编号
	ClientId uint // 后台管理-admin=1;移动端front=0

	OpenId     string
	SessionKey string
}
