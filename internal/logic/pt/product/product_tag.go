package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sProductTag struct{}

func init() {
	service.RegisterProductTag(NewProductTag())
}

func NewProductTag() *sProductTag {
	return &sProductTag{}
}

// Find 查询数据
func (s *sProductTag) Find(ctx context.Context, in *do.ProductTagListInput) (out []*entity.ProductTag, err error) {
	out, err = dao.ProductTag.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductTag) List(ctx context.Context, in *do.ProductTagListInput) (out *do.ProductTagListOutput, err error) {
	out, err = dao.ProductTag.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductTag) Add(ctx context.Context, in *do.ProductTag) (lastInsertId int64, err error) {
	n, errCount := dao.ProductTag.Count(ctx, &do.ProductTagListInput{
		Where: do.ProductTag{
			TagName: in.TagName,
		},
	})
	if errCount != nil {
		return 0, errCount
	}
	if n > 0 {
		return 0, gerror.NewCode(code.ProductTagExists, "标签名重复")
	}
	lastInsertId, err = dao.ProductTag.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductTag) Edit(ctx context.Context, in *do.ProductTag) (affected int64, err error) {
	q := &do.ProductTagListInput{
		Where: do.ProductTag{
			TagName: in.TagName,
		},
	}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.ProductTag.Columns().Id,
		Val:    in.Id,
		Symbol: ml.NE,
	})
	n, errCount := dao.ProductTag.Count(ctx, q)
	if errCount != nil {
		return 0, errCount
	}
	if n > 0 {
		return 0, gerror.NewCode(code.ProductTagExists, "标签名重复")
	}

	_, err = dao.ProductTag.EditWhere(ctx, &do.ProductTagListInput{
		Where: do.ProductTag{
			Id:      in.Id,
			StoreId: service.BizCtx().GetStoreId(ctx),
		},
	}, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductTag) Remove(ctx context.Context, id any) (affected int64, err error) {
	errTx := dao.ProductTag.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errBindTag := dao.ProductBindTag.RemoveWhere(ctx, &do.ProductBindTagListInput{
			Where: do.ProductBindTag{TagId: id},
		})
		if errBindTag != nil {
			return errBindTag
		}
		affected, err = dao.ProductTag.RemoveWhere(ctx, &do.ProductTagListInput{
			Where: do.ProductTag{
				Id:      id,
				StoreId: service.BizCtx().GetStoreId(ctx),
			},
		})
		return err
	})

	return affected, errTx
}

func (s *sProductTag) Enable(ctx context.Context, id any, enable bool) error {
	_, err := dao.ProductTag.EditWhere(ctx, &do.ProductTagListInput{
		Where: do.ProductTag{
			Id: id,
		},
	}, &do.ProductTag{Enable: enable})

	if err != nil {
		return err
	}

	return err
}

// GetTagMpByPid 根据商品id获取标签
func (s *sProductTag) GetTagMpByPid(ctx context.Context, productIds []uint64) (map[uint64][]*entity.ProductTag, error) {
	type tmp struct {
		ProductId uint64 `json:"product_id"`
		entity.ProductTag
	}
	res := make([]*tmp, 0)
	err := dao.ProductBindTag.Ctx(ctx).As("bt").
		InnerJoin(dao.ProductTag.Table(), "pt", "bt.tag_id = pt.id").
		WhereIn("bt."+dao.ProductBindTag.Columns().ProductId, productIds).Fields("pt.*,bt.product_id").Scan(&res)

	if err != nil {
		return nil, err
	}
	out := make(map[uint64][]*entity.ProductTag, len(res))
	if len(res) == 0 {
		return nil, nil
	}
	for _, v := range res {
		if _, ok := out[v.ProductId]; !ok {
			out[v.ProductId] = make([]*entity.ProductTag, 0)
		}
		out[v.ProductId] = append(out[v.ProductId], &v.ProductTag)

	}

	return out, nil
}

// GetH5ListForSeller 规格列表
func (s *sProductTag) buildQueryForSelectList(ctx context.Context, in *model.SellerPtTagInput) *do.ProductTagListInput {
	query := &do.ProductTagListInput{
		BaseList: in.BaseList,
	}
	query.Sidx = ""
	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductTag.Columns().BuildIn,
	})
	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductTag.Columns().TagSort,
	})
	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductTag.Columns().Id,
	})
	if in.StoreId != 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().Where(dao.ProductTag.Columns().StoreId, in.StoreId),
					).
					WhereOr(
						q.Builder().Where(dao.ProductTag.Columns().StoreId, 0),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if in.TagId > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductTag.Columns().Id,
			Val:    in.TagId,
			Symbol: ml.EQ,
		})
	}
	if len(in.Search) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductTag.Columns().TagName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	return query
}

// GetSelectList 规格列表
func (s *sProductTag) GetSelectList(ctx context.Context, in *model.SellerPtTagInput) ([]*entity.ProductTag, error) {
	query := s.buildQueryForSelectList(ctx, in)
	list, err := s.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	out := make([]*entity.ProductTag, 0, 10)
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}

	return out, nil
}

// GetListForSeller 规格列表
func (s *sProductTag) GetListForSeller(ctx context.Context, in *model.SellerPtTagInput) (*model.SellerPtTagOutput, error) {
	query := s.buildQueryForSelectList(ctx, in)
	list, err := s.List(ctx, query)
	if err != nil {
		return nil, err
	}
	out := &model.SellerPtTagOutput{
		Items: make([]*model.SellerPtTagVo, 0),
	}
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	return out, nil
}

// GetListForBuyer Tag列表
func (s *sProductTag) GetListForBuyer(ctx context.Context, in *model.BuyerPtTagInput) (*model.BuyerPtTagOutput, error) {
	query := s.buildQueryForSelectList(ctx, (*model.SellerPtTagInput)(in))
	list, err := s.List(ctx, query)
	if err != nil {
		return nil, err
	}
	out := &model.BuyerPtTagOutput{
		Items: make([]*model.BuyerPtTagVo, 0),
	}
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	return out, nil
}
