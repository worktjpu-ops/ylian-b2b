package analytics

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

type BuyerProductCommentListReq struct {
	g.Meta `path:"/analytics/product/comment" tags:"看数据" method:"get" summary:"商品评论统计"  auth:"res:BuyerComment:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"          dc:"排序条件" v:"required|in:asc,desc"`
	Sidx string `json:"sidx"  d:"comment_time"  dc:"排序字段" v:"required|in:comment_time"`

	CommentTags []int       `json:"comment_tags" v:"required#请选择标签" where:"IN_ARR" dc:"评论标签"`
	StartTime   *gtime.Time `json:"start_time" dc:"开始日期" field:"comment_time" where:"GE"`
	EndTime     *gtime.Time `json:"end_time" dc:"结束日期"  field:"comment_time" where:"LT"`
}

type BuyerProductCommentListRes *model.ProductCommentListOutput
