package buyer

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type YlBuyerUserSoftRemoveReq struct {
	g.Meta `path:"/buyer/account/softRemove" tags:"账号管理" method:"post" summary:"账号软删除接口"  auth:"res:YlBuyerManager:d"`

	UserId uint `json:"user_id" v:"required#请输入账号编号"   dc:"账号信息"`
}

type YlBuyerUserSoftRemoveRes struct {
}

type YlBuyerUserListReq struct {
	g.Meta `path:"/buyer/account/list" tags:"会员管理" method:"get" summary:"用户列表接口"  auth:"res:YlBuyerManager:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"user_id"      v:"required|in:user_id"               dc:"排序字段" `
	model.TimeRange

	Search string `json:"search"          v:"y_search"` // 搜索
}

type YlBuyerUserListRes model.UserInfoListOutput
