package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// BuyerPtCommentReq 商品详情评论
type BuyerPtCommentReq struct {
	g.Meta `path:"/pt/product/detail/comment" tags:"商品" method:"get" summary:"商品SPU详情"  auth:"res:BuyerComment:r"`

	model.PaginationInput
	Sort      string `json:"sort"  d:"desc"          dc:"排序条件" v:"required|in:asc,desc"`
	Sidx      string `json:"sidx"  d:"comment_time"  dc:"排序字段" v:"required|in:comment_time"`
	ProductId int64  `json:"product_id"  v:"required#请输入商品编号" description:"SPU编号"` // SPU编号
}

// BuyerPtCommentRes 商品详情评论响应结构体
type BuyerPtCommentRes model.ProductCommentListOutput
