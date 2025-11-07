package store

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sStoreTag struct{}

func init() {
	service.RegisterStoreTag(NewStoreTag())
}

func NewStoreTag() *sStoreTag {
	return &sStoreTag{}
}

// Get 查询一条记录
func (s *sStoreTag) Get(ctx context.Context, id any) (out *entity.StoreTag, err error) {
	out, err = dao.StoreTag.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// Gets 读取多条兑换码
func (s *sStoreTag) Gets(ctx context.Context, id any) (list []*entity.StoreTag, err error) {
	list, err = dao.StoreTag.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreTag) Find(ctx context.Context, in *do.StoreTagListInput) (out []*entity.StoreTag, err error) {
	out, err = dao.StoreTag.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreTag) List(ctx context.Context, in *do.StoreTagListInput) (out *do.StoreTagListOutput, err error) {
	out, err = dao.StoreTag.List(ctx, in)

	return out, err
}

// checkBuyerIsCustomer 检查店铺ID是否是客户店铺
func (s *sStoreTag) checkBuyerIsCustomer(ctx context.Context, storeId uint, buyerStoreIds []uint) error {
	if len(buyerStoreIds) == 0 {
		return nil
	}
	res, errStoreCustomer := service.StoreCustomer().GetBuyerStoreIdsOfSeller(ctx, storeId)
	if errStoreCustomer != nil {
		return errStoreCustomer
	}
	if len(res) == 0 {
		return gerror.New("客户不存在")
	}
	for _, buyerStoreId := range buyerStoreIds {
		isExists := false
		for _, v := range res {
			if v == buyerStoreId {
				isExists = true
			}
		}
		if !isExists {
			return gerror.New("客户不存在")
		}
	}
	return nil
}

// checkTagBelongToStore 检查标签是否属于店铺
func (s *sStoreTag) checkTagBelongToStore(ctx context.Context, storeId uint, tagId []int64) error {
	if len(tagId) == 0 {
		return nil
	}
	res, errStoreTag := service.StoreTag().Find(ctx, &do.StoreTagListInput{
		Where: do.StoreTag{
			StoreId: storeId,
			TagId:   tagId,
		},
	})
	if errStoreTag != nil {
		return errStoreTag
	}
	if len(res) == 0 {
		return gerror.New("标签不存在")
	}
	for _, tag := range tagId {
		isExists := false
		for _, v := range res {
			if v.TagId == tag {
				isExists = true
			}
		}
		if !isExists {
			return gerror.New("标签不存在")
		}
	}
	return nil
}

// Add 新增
func (s *sStoreTag) Add(ctx context.Context, in *model.SellerTagAdd) (lastInsertId int64, err error) {
	errTx := dao.StoreTag.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err = s.checkBuyerIsCustomer(ctx, in.StoreId, in.BuyerStoreIdS); err != nil {
			return err
		}

		tags, errFind := s.Find(ctx, &do.StoreTagListInput{
			Where: do.StoreTag{
				TagName: in.TagName,
				StoreId: in.StoreId,
			},
		})
		if errFind != nil {
			return errFind
		}
		if len(tags) > 0 {
			return gerror.NewCode(code.TagNameRepeat)
		}
		tag := do.StoreTag{
			TagName:  in.TagName,
			StoreId:  in.StoreId,
			SellerId: in.SellerId,
			TagState: consts.TagStateEnable,
		}
		lastInsertId, err = dao.StoreTag.Add(ctx, &tag)
		if err != nil {
			return err
		}
		if len(in.BuyerStoreIdS) > 0 {
			bind := make([]*model.SellerTagBind, 0, len(in.BuyerStoreIdS))
			for _, v := range in.BuyerStoreIdS {
				bind = append(bind, &model.SellerTagBind{
					TagId:        lastInsertId,
					StoreId:      in.StoreId,
					BuyerStoreId: v,
				})
			}
			return s.doBindCustomer(ctx, bind)
		}
		return nil
	})
	if errTx != nil {
		return 0, errTx
	}
	return lastInsertId, nil
}

// Edit 编辑
func (s *sStoreTag) Edit(ctx context.Context, in *model.SellerTagEdit) (affected int64, err error) {
	errTx := dao.StoreTag.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		q := &do.StoreTagListInput{
			Where: do.StoreTag{
				TagName: in.TagName,
				StoreId: in.StoreId,
			},
		}
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StoreTag.Columns().TagId, Val: in.TagId, Symbol: ml.NE,
		})
		tags, errFind := s.Find(ctx, q)
		if errFind != nil {
			return errFind
		}
		if len(tags) > 0 {
			return gerror.NewCode(code.TagNameRepeat)
		}
		tag := do.StoreTag{
			TagName:  in.TagName,
			SellerId: in.SellerId,
		}
		if affected, err = dao.StoreTag.Edit(ctx, in.TagId, &tag); err != nil {
			return err
		}

		return s.BindCustomerToTag(ctx, in.BuyerStoreIdS, in.StoreId, in.TagId)
	})
	if errTx != nil {
		return 0, errTx
	}
	return affected, nil
}

// BindCustomerToTag 绑定客户到标签
func (s *sStoreTag) BindCustomerToTag(ctx context.Context, buyerStoreIds []uint, storeId uint, tagId int64) error {
	if err := s.checkBuyerIsCustomer(ctx, storeId, buyerStoreIds); err != nil {
		return err
	}
	if err := s.checkTagBelongToStore(ctx, storeId, []int64{tagId}); err != nil {
		return err
	}

	// 删除旧数据
	old, errStoreCustomerTag := dao.StoreCustomerTag.Find(ctx, &do.StoreCustomerTagListInput{
		Where: do.StoreCustomerTag{
			TagId:   tagId,
			StoreId: storeId,
		},
	})
	if errStoreCustomerTag != nil {
		return errStoreCustomerTag
	}
	delBuyerStoreIds := make([]uint, 0, len(old))
	for i := range old {
		isExists := false
		for k := range buyerStoreIds {
			if old[i].BuyerStoreId == buyerStoreIds[k] {
				isExists = true
				break
			}
		}
		if !isExists {
			delBuyerStoreIds = append(delBuyerStoreIds, old[i].BuyerStoreId)
		}
	}
	if len(delBuyerStoreIds) > 0 {
		_, errRemove := dao.StoreCustomerTag.RemoveWhere(ctx, &do.StoreCustomerTagListInput{
			Where: do.StoreCustomerTag{
				TagId:        tagId,
				StoreId:      storeId,
				BuyerStoreId: delBuyerStoreIds,
			},
		})
		if errRemove != nil {
			return errRemove
		}
	}
	if len(buyerStoreIds) > 0 {
		// 添加新数据
		bind := make([]*model.SellerTagBind, 0, len(buyerStoreIds))
		for _, v := range buyerStoreIds {
			bind = append(bind, &model.SellerTagBind{
				TagId:        tagId,
				StoreId:      storeId,
				BuyerStoreId: v,
			})
		}
		return s.doBindCustomer(ctx, bind)
	}
	return nil
}

// BindTagToCustomer 绑定标签到客户
func (s *sStoreTag) BindTagToCustomer(ctx context.Context, storeId uint, tagIds []int64, buyerStoreId uint) error {
	errTx := dao.StoreCustomerTag.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := s.checkBuyerIsCustomer(ctx, storeId, []uint{buyerStoreId}); err != nil {
			return err
		}
		if err := s.checkTagBelongToStore(ctx, storeId, tagIds); err != nil {
			return err
		}
		// 删除旧数据
		old, errStoreCustomerTag := dao.StoreCustomerTag.Find(ctx, &do.StoreCustomerTagListInput{
			Where: do.StoreCustomerTag{
				BuyerStoreId: buyerStoreId,
				StoreId:      storeId,
			},
		})
		if errStoreCustomerTag != nil {
			return errStoreCustomerTag
		}
		delTagIds := make([]int64, 0, len(old))
		for i := range old {
			isExists := false
			for k := range tagIds {
				if old[i].TagId == tagIds[k] {
					isExists = true
					break
				}
			}
			if !isExists {
				delTagIds = append(delTagIds, old[i].TagId)
			}
		}
		if len(delTagIds) > 0 {
			_, errRemove := dao.StoreCustomerTag.RemoveWhere(ctx, &do.StoreCustomerTagListInput{
				Where: do.StoreCustomerTag{
					BuyerStoreId: buyerStoreId,
					StoreId:      storeId,
					TagId:        delTagIds,
				},
			})
			if errRemove != nil {
				return errRemove
			}
		}
		if len(tagIds) > 0 {
			bind := make([]*model.SellerTagBind, 0, len(tagIds))
			for _, v := range tagIds {
				bind = append(bind, &model.SellerTagBind{
					TagId:        v,
					StoreId:      storeId,
					BuyerStoreId: buyerStoreId,
				})
			}
			return s.doBindCustomer(ctx, bind)
		}
		return nil
	})
	if errTx != nil {
		return errTx
	}
	return nil
}

// doBindCustomer 绑定客户
func (s *sStoreTag) doBindCustomer(ctx context.Context, in []*model.SellerTagBind) error {
	if len(in) == 0 {
		return nil
	}
	data := make([]*do.StoreCustomerTag, 0, len(in))
	for _, v := range in {
		data = append(data, &do.StoreCustomerTag{
			StoreId:      v.StoreId,
			BuyerStoreId: v.BuyerStoreId,
			TagId:        v.TagId,
		})
	}
	_, err := dao.StoreCustomerTag.Saves(ctx, data)
	if err != nil {
		return err
	}
	return nil
}

// Remove 删除多条记录模式
func (s *sStoreTag) Remove(ctx context.Context, id any) (affected int64, err error) {
	errTX := dao.StoreTag.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errStoreCustomerTag := dao.StoreCustomerTag.RemoveWhere(ctx, &do.StoreCustomerTagListInput{
			Where: do.StoreCustomerTag{
				TagId: id,
			},
		})
		if errStoreCustomerTag != nil {
			return errStoreCustomerTag
		}
		_, errProductReleaseScope := dao.ProductReleaseScope.RemoveWhere(ctx, &do.ProductReleaseScopeListInput{
			Where: do.ProductReleaseScope{
				ScopeVal: id,
				ScopeOpt: consts.ScopeObjTag,
			},
		})
		if errProductReleaseScope != nil {
			return errProductReleaseScope
		}
		affected, err = dao.StoreTag.Remove(ctx, id)
		if err != nil {
			return err
		}

		return nil
	})
	return affected, errTX
}

// UpdateState 更新状态
func (s *sStoreTag) UpdateState(ctx context.Context, id any, state model.TagStateEnum) (affected int64, err error) {
	affected, err = dao.StoreTag.EditWhere(ctx,
		&do.StoreTagListInput{
			Where: do.StoreTag{
				TagId: id,
			},
		},
		&do.StoreTag{
			TagState: state,
		},
	)

	if err != nil {
		return 0, err
	}

	return affected, nil
}

// UpdateFreeState 更新状态
func (s *sStoreTag) UpdateFreeState(ctx context.Context, id any, state model.FreeStateEnum) (affected int64, err error) {
	affected, err = dao.StoreTag.EditWhere(ctx,
		&do.StoreTagListInput{
			Where: do.StoreTag{
				TagId: id,
			},
		},
		&do.StoreTag{
			FreeState: state,
		},
	)

	if err != nil {
		return 0, err
	}

	return affected, nil
}
func (s *sStoreTag) buildQuery(ctx context.Context, in *model.SellerTagListInput) (*do.StoreTagListInput, error) {
	query := do.StoreTagListInput{
		BaseList: in.BaseList,
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreTag.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreTag.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	if in.StoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.StoreTag.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if in.TagState > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.StoreTag.Columns().TagState,
			Val:    in.TagState,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.Search) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.StoreTag.Columns().TagName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	return &query, nil
}

// GetTagDetail 获取标签详情
func (s *sStoreTag) GetTagDetail(ctx context.Context, storeId uint, tagId uint64) (*model.SellerTagDetail, error) {
	tag, err := s.Get(ctx, tagId)
	if err != nil {
		return nil, err
	}
	if tag == nil || tag.StoreId != storeId {
		return nil, nil
	}
	out := &model.SellerTagDetail{
		StoreTag: *tag,
	}
	query := &model.SellerTagCustomerListInput{
		TagId:   gconv.Int64(tagId),
		StoreId: storeId,
	}
	customers, errBindCustomerList := s.GetTagCustomerList(ctx, query)
	if errBindCustomerList != nil {
		return nil, errBindCustomerList
	}
	out.BuyerStore = customers.Items
	return out, nil
}

func (s *sStoreTag) GetListForSeller(ctx context.Context, in *model.SellerTagListInput) (*do.StoreTagListOutput, error) {
	query, err := s.buildQuery(ctx, in)
	if err != nil {
		return nil, err
	}
	return dao.StoreTag.List(ctx, query)
}

func (s *sStoreTag) GetListForAdmin(ctx context.Context, in *model.TagListInput) (out model.TagListOutput, err error) {
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*model.TagListVo, 0)
	err = dao.StoreAdminTag.Ctx(ctx).Fields(
		dao.StoreAdminTag.Columns().TagId,
		dao.StoreAdminTag.Columns().TagName,
		dao.StoreAdminTag.Columns().TagState,
	).
		Where(dao.StoreAdminTag.Columns().StoreType, in.StoreType).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}
	return
}

func (s *sStoreTag) buildBindCustomerQuery(ctx context.Context, in *model.SellerTagCustomerListInput) (*do.StoreCustomerListInput, error) {
	query := do.StoreCustomerListInput{
		BaseList: in.BaseList,
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	if in.StoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomer.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.Search) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.TagId) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "ct." + dao.StoreCustomerTag.Columns().TagId,
			Val:    in.TagId,
			Symbol: ml.EQ,
		})
	}
	return &query, nil
}

func (s *sStoreTag) getBindCustomerList(ctx context.Context, in *do.StoreCustomerListInput) (*model.SellerTagCustomerListOutput, error) {
	sub := dao.StoreCustomer.Ctx(ctx).As("sc").
		InnerJoin(dao.StoreCustomerTag.Table(), "ct", "sc.buyer_store_id = ct.buyer_store_id").
		InnerJoin(dao.StoreBase.Table(), "sb", "sb.store_id = sc.buyer_store_id")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out := &model.SellerTagCustomerListOutput{
		Items: make([]*model.StoreBaseVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size
	// 查询记录总数
	count, err1 := sub.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub = sub.Fields("sb.*")

	// 排序
	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
		}
	}

	// 分页
	sub = sub.Page(in.Page, in.Size)

	// 对象转换
	if err := sub.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// GetTagCustomerList 获取绑定客户列表
func (s *sStoreTag) GetTagCustomerList(ctx context.Context, in *model.SellerTagCustomerListInput) (*model.SellerTagCustomerListOutput, error) {
	query, err := s.buildBindCustomerQuery(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.getBindCustomerList(ctx, query)
}

// GetCustomerTag 获取客户标签
func (s *sStoreTag) GetCustomerTag(ctx context.Context, storeId uint, buyerStoreId uint) ([]*entity.StoreTag, error) {
	res, err := dao.StoreCustomerTag.Find(ctx, &do.StoreCustomerTagListInput{
		Where: do.StoreCustomerTag{
			StoreId:      storeId,
			BuyerStoreId: buyerStoreId,
		},
	})
	if err != nil {
		return nil, err
	}
	tagIds := make([]int64, 0, len(res))
	for _, it := range res {
		tagIds = append(tagIds, it.TagId)
	}
	out, errTag := dao.StoreTag.Find(ctx, &do.StoreTagListInput{
		Where: do.StoreTag{
			TagId:    tagIds,
			TagState: consts.TagStateEnable,
		},
	})
	return out, errTag
}

// GetCustomerTagMap 获取客户标签
func (s *sStoreTag) GetCustomerTagMap(ctx context.Context, storeId uint, buyerStoreIds []uint) (map[uint][]*entity.StoreTag, error) {
	res, err := dao.StoreCustomerTag.Find(ctx, &do.StoreCustomerTagListInput{
		Where: do.StoreCustomerTag{
			StoreId:      storeId,
			BuyerStoreId: buyerStoreIds,
		},
		BaseList: ml.BaseList{
			Order: []*ml.BaseOrder{
				{
					Sort: ml.ORDER_BY_DESC,
					Sidx: dao.StoreCustomerTag.Columns().CreatedAt,
				},
				{
					Sort: ml.ORDER_BY_ASC,
					Sidx: dao.StoreCustomerTag.Columns().TagId,
				},
			},
		},
	})
	if err != nil {
		return nil, err
	}
	tagIds := make([]int64, 0, len(res))
	buyerStoreTagIdMp := make(map[uint][]uint, len(res))
	for _, it := range res {
		if _, ok := buyerStoreTagIdMp[it.BuyerStoreId]; !ok {
			buyerStoreTagIdMp[it.BuyerStoreId] = make([]uint, 0)
		}
		buyerStoreTagIdMp[it.BuyerStoreId] = append(buyerStoreTagIdMp[it.BuyerStoreId], uint(it.TagId))
		tagIds = append(tagIds, it.TagId)
	}

	tags, errTag := dao.StoreTag.Find(ctx, &do.StoreTagListInput{
		Where: do.StoreTag{
			TagId:    tagIds,
			TagState: consts.TagStateEnable,
		},
	})
	if errTag != nil {
		return nil, errTag
	}
	tagMp := make(map[int64]*entity.StoreTag, len(tags))
	for _, it := range tags {
		tagMp[it.TagId] = it
	}

	out := make(map[uint][]*entity.StoreTag, len(buyerStoreTagIdMp))
	for buyerStoreId := range buyerStoreTagIdMp {
		if _, ok := out[buyerStoreId]; !ok {
			out[buyerStoreId] = make([]*entity.StoreTag, 0)
		}
		for _, tagId := range buyerStoreTagIdMp[buyerStoreId] {
			if tag, ok := tagMp[int64(tagId)]; ok {
				out[buyerStoreId] = append(out[buyerStoreId], tag)
			}
		}
	}

	return out, nil
}

// IsBuyerInCustomerTag 判断采购商是否在标签里面
func (s *sStoreTag) IsBuyerInCustomerTag(ctx context.Context, storeId uint, buyerStoreId uint) ([]*entity.StoreTag, error) {
	res, err := dao.StoreCustomerTag.Find(ctx, &do.StoreCustomerTagListInput{
		Where: do.StoreCustomerTag{
			StoreId:      storeId,
			BuyerStoreId: buyerStoreId,
		},
	})
	if err != nil {
		return nil, err
	}
	tagIds := make([]int64, 0, len(res))
	for _, it := range res {
		tagIds = append(tagIds, it.TagId)
	}
	out, errTag := dao.StoreTag.Find(ctx, &do.StoreTagListInput{
		Where: do.StoreTag{
			TagId:    tagIds,
			TagState: consts.TagStateEnable,
		},
	})
	return out, errTag
}
