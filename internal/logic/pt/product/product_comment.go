package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"yinglianai.com/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
)

type sProductComment struct{}

func init() {
	service.RegisterProductComment(NewProductComment())
}

func NewProductComment() *sProductComment {
	return &sProductComment{}
}

// Find 查询数据
func (s *sProductComment) Find(ctx context.Context, in *model.ProductCommentListInput) (out []*entity.ProductComment, err error) {
	out, err = dao.ProductComment.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductComment) List(ctx context.Context, in *model.ProductCommentListInput) (out *model.ProductCommentListOutput, err error) {
	out, err = dao.ProductComment.List(ctx, in)
	if err != nil || len(out.Items) == 0 {
		return out, err
	}
	storeIds := make([]int64, 0)
	for _, comment := range out.Items {
		storeIds = append(storeIds, comment.BuyerStoreId)
		storeIds = append(storeIds, int64(comment.StoreId))
	}
	storeBases, errStoreBase := dao.StoreBase.Gets(ctx, array.ArrayUnique(storeIds))
	if errStoreBase != nil {
		return out, errStoreBase
	}
	for _, comment := range out.Items {
		for _, v := range storeBases {
			if comment.StoreId == v.StoreId {
				comment.StoreLogo = v.StoreLogo
				comment.StoreName = v.StoreName
			}
			if comment.BuyerStoreId == int64(v.StoreId) {
				comment.BuyerStoreLogo = v.StoreLogo
				comment.BuyerStoreName = v.StoreName
			}
		}
	}
	return out, err
}

// BatchSave 新增
func (s *sProductComment) BatchSave(ctx context.Context, in []*do.ProductComment) (err error) {
	errTX := dao.ProductComment.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errSaves := dao.ProductComment.Saves(ctx, in)
		if errSaves != nil {
			return errSaves
		}
		return nil
	})
	return errTX
}

// Add 新增
func (s *sProductComment) Add(ctx context.Context, in *do.ProductComment) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductComment.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductComment) Edit(ctx context.Context, in *do.ProductComment) (affected int64, err error) {
	_, err = dao.ProductComment.Edit(ctx, in.CommentId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductComment) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.ProductComment.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetList 获取商品评论列表
func (s *sProductComment) GetList(ctx context.Context, productCommentListReq *model.ProductCommentListInput) (out *model.ProductCommentListOutput, err error) {
	out, err = s.List(ctx, productCommentListReq)
	if err != nil {
		return nil, err
	}

	if g.IsEmpty(out.Items) {
		return out, nil
	}
	commentList := out.Items
	productIds := array.Column(commentList, "ProductId")
	productBases, errProductBase := dao.ProductBase.Gets(ctx, productIds)
	if errProductBase != nil {
		return nil, errProductBase
	}

	productNameMap := make(map[uint64]string)
	if !g.IsEmpty(productBases) {
		for _, productBase := range productBases {
			productNameMap[productBase.ProductId] = productBase.ProductName
		}
	}

	for i := range commentList {
		// 产品名称
		if !g.IsEmpty(productNameMap) {
			commentList[i].ProductName = productNameMap[commentList[i].ProductId]
		}
	}

	return out, nil
}
