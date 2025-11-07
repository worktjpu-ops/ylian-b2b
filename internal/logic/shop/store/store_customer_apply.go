package store

import (
	"context"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreCustomerApply struct{}

func init() {
	service.RegisterStoreCustomerApply(NewStoreCustomerApply())
}

func NewStoreCustomerApply() *sStoreCustomerApply {
	return &sStoreCustomerApply{}
}

// Get 查询一条记录
func (s *sStoreCustomerApply) Get(ctx context.Context, id any) (out *entity.StoreCustomerApply, err error) {
	var entities []*entity.StoreCustomerApply
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreCustomerApply) Gets(ctx context.Context, id any) (list []*entity.StoreCustomerApply, err error) {
	list, err = dao.StoreCustomerApply.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreCustomerApply) Find(ctx context.Context, in *do.StoreCustomerApplyListInput) (out []*entity.StoreCustomerApply, err error) {
	out, err = dao.StoreCustomerApply.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreCustomerApply) List(ctx context.Context, in *do.StoreCustomerApplyListInput) (out *do.StoreCustomerApplyListOutput, err error) {
	out, err = dao.StoreCustomerApply.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreCustomerApply) Add(ctx context.Context, in *do.StoreCustomerApply) (lastInsertId int64, err error) {
	errTX := dao.StoreCustomerApply.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		c, errCustomer := service.StoreCustomer().Find(ctx, &do.StoreCustomerListInput{
			Where: do.StoreCustomer{
				StoreId:      in.StoreId,
				BuyerStoreId: in.BuyerStoreId,
			},
		})
		if errCustomer != nil {
			return errCustomer
		}
		if len(c) > 0 {
			return gerror.NewCode(code.CustomerRepeatAdd, "已合作，不需要再申请")
		}

		apply, errStoreCustomerApply := dao.StoreCustomerApply.Find(ctx, &do.StoreCustomerApplyListInput{
			Where: do.StoreCustomerApply{
				StoreId:      in.StoreId,
				BuyerStoreId: in.BuyerStoreId,
				ApplyState:   []model.ApplyStateEnum{consts.ApplyStateApply},
			},
		})
		if errStoreCustomerApply != nil {
			return errStoreCustomerApply
		}
		if len(apply) > 0 {
			if model.ApplyTypeEnum(apply[0].ApplyType) == consts.ApplyTypeB2S {
				return gerror.NewCode(code.CustomerApplyRepeat, "合作客户已申请，不能重复申请")
			} else {
				return gerror.NewCode(code.CustomerApplyRepeat, "供应商已申请，不能重复申请")
			}
		}

		lastInsertId, err = dao.StoreCustomerApply.Add(ctx, in)
		if err != nil {
			return err
		}
		if in.ApplyType.(model.ApplyTypeEnum) == consts.ApplyTypeB2S {
			// 供应商开启申请自动通过
			setup, errSetUp := service.StoreSetup().Get(ctx, in.StoreId)
			if errSetUp != nil {
				return errSetUp
			}
			if setup != nil && setup.FriendApplyAudit {
				input := entity.StoreCustomerApply{}
				input.ApplyId = lastInsertId
				input.ApplyState = int(consts.ApplyStateAgree)
				input.StoreId = gvar.New(in.StoreId).Uint()
				input.SellerId = 0
				if errAudit := service.StoreCustomerApply().SellerAudit(ctx, &input); errAudit != nil {
					return errAudit
				}
			}
		}
		return nil
	})
	return lastInsertId, errTX
}

// Edit 编辑
func (s *sStoreCustomerApply) Edit(ctx context.Context, in *do.StoreCustomerApply) (affected int64, err error) {
	_, err = dao.StoreCustomerApply.Edit(ctx, in.ApplyId, in)

	if err != nil {
		return 0, err
	}
	return
}

// SellerAudit 审核
func (s *sStoreCustomerApply) SellerAudit(ctx context.Context, in *entity.StoreCustomerApply) error {
	errTX := dao.StoreCustomerApply.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if model.ApplyStateEnum(in.ApplyState) != consts.ApplyStateAgree &&
			model.ApplyStateEnum(in.ApplyState) != consts.ApplyStateRefuse {
			return gerror.NewCode(code.CustomerApplyAuditFail, "审核状态错误")
		}

		res, err := dao.StoreCustomerApply.FindOne(ctx, &do.StoreCustomerApplyListInput{
			Where: do.StoreCustomerApply{
				ApplyId:   in.ApplyId,
				StoreId:   in.StoreId,
				ApplyType: consts.ApplyTypeB2S,
			},
		})
		if err != nil {
			return err
		}
		if res == nil {
			return gerror.NewCode(code.CustomerApplyNoExists, "申请不存在，审核失败")
		}
		if model.ApplyStateEnum(res.ApplyState) != consts.ApplyStateApply {
			return gerror.NewCode(code.CustomerApplyAuditFail, "申请已审核过，不能重复审核")
		}

		_, err = dao.StoreCustomerApply.Edit(ctx, in.ApplyId, &do.StoreCustomerApply{
			ApplyState: in.ApplyState,
			SellerId:   in.SellerId,
		})

		if err != nil {
			return err
		}
		if model.ApplyStateEnum(in.ApplyState) == consts.ApplyStateAgree {
			errBind := service.StoreCustomer().BatchBindStore(ctx, &model.BatchBindBuyerInput{
				BuyerStoreIds: []uint{res.BuyerStoreId},
				StoreId:       res.StoreId,
				BuyerId:       res.BuyerId,
				SellerId:      res.SellerId,
				Scene:         "Apply",
			})
			if errBind != nil {
				return errBind
			}
		}
		return err
	})

	return errTX
}

// BuyerAudit 审核
func (s *sStoreCustomerApply) BuyerAudit(ctx context.Context, in *entity.StoreCustomerApply) error {
	errTX := dao.StoreCustomerApply.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if model.ApplyStateEnum(in.ApplyState) != consts.ApplyStateAgree &&
			model.ApplyStateEnum(in.ApplyState) != consts.ApplyStateRefuse {
			return gerror.NewCode(code.CustomerApplyAuditFail, "审核状态错误")
		}

		res, err := dao.StoreCustomerApply.FindOne(ctx, &do.StoreCustomerApplyListInput{
			Where: do.StoreCustomerApply{
				ApplyId:      in.ApplyId,
				BuyerStoreId: in.BuyerStoreId,
				ApplyType:    consts.ApplyTypeS2B,
			},
		})
		if err != nil {
			return err
		}
		if res == nil {
			return gerror.NewCode(code.CustomerApplyNoExists, "申请不存在，审核失败")
		}
		if model.ApplyStateEnum(res.ApplyState) != consts.ApplyStateApply {
			return gerror.NewCode(code.CustomerApplyAuditFail, "申请已审核过，不能重复审核")
		}

		_, err = dao.StoreCustomerApply.Edit(ctx, in.ApplyId, &do.StoreCustomerApply{
			ApplyState: in.ApplyState,
			BuyerId:    in.BuyerId,
		})

		if err != nil {
			return err
		}
		if model.ApplyStateEnum(in.ApplyState) == consts.ApplyStateAgree {
			errBind := service.StoreCustomer().BatchBindStore(ctx, &model.BatchBindBuyerInput{
				BuyerStoreIds: []uint{res.BuyerStoreId},
				StoreId:       res.StoreId,
				BuyerId:       res.BuyerId,
				SellerId:      res.SellerId,
				Scene:         "Apply",
			})
			if errBind != nil {
				return errBind
			}
		}
		return err
	})

	return errTX
}

// Remove 删除多条记录模式
func (s *sStoreCustomerApply) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreCustomerApply.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetListForSeller 获取客户申请
func (s *sStoreCustomerApply) GetListForSeller(ctx context.Context, in *model.SellerCustomerApplyListInput) (*model.SellerCustomerApplyListOutput, error) {
	query := &do.StoreCustomerApplyListInput{
		BaseList: in.BaseList,
	}
	if in.Search != "" {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.StoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().BuyerStoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.ApplyType) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().ApplyType,
			Val:    in.ApplyType,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.ApplyState) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().ApplyState,
			Val:    in.ApplyState,
			Symbol: ml.IN,
		})
	}

	res, err := dao.StoreCustomerApply.ListLeftJoinBuyerStoreBase(ctx, query)
	if err != nil {
		return nil, err
	}

	out := &model.SellerCustomerApplyListOutput{
		Items:   make([]*model.SellerCustomerApplyVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}
	if len(res.Items) == 0 {
		return out, nil
	}
	storeIds := make([]uint, 0)
	for i := range res.Items {
		vo := model.SellerCustomerApplyVo{
			StoreCustomerApply: *res.Items[i],
		}
		out.Items = append(out.Items, &vo)
		storeIds = append(storeIds, vo.BuyerStoreId)
	}
	mp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)

	if errStoreBase != nil {
		return nil, errStoreBase
	}
	mpInfo, errStoreInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, storeIds)

	if errStoreInfo != nil {
		return nil, errStoreInfo
	}
	for i := range out.Items {
		if _, ok := mp[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].BuyerStore = mp[out.Items[i].BuyerStoreId]
		}
		if _, ok := mpInfo[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].BuyerStoreInfo = mpInfo[out.Items[i].BuyerStoreId]
		}
	}
	return out, nil
}

// GetListForBuyer 分页读取
func (s *sStoreCustomerApply) GetListForBuyer(ctx context.Context, in *model.BuyerCustomerApplyListInput) (*model.BuyerCustomerApplyListOutput, error) {
	query := &do.StoreCustomerApplyListInput{
		BaseList: in.BaseList,
	}
	if in.Search != "" {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.StoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().BuyerStoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}

	if !g.IsEmpty(in.ApplyType) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().ApplyType,
			Val:    in.ApplyType,
			Symbol: ml.IN,
		})
	}

	if !g.IsEmpty(in.ApplyState) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sc." + dao.StoreCustomerApply.Columns().ApplyState,
			Val:    in.ApplyState,
			Symbol: ml.IN,
		})
	}

	res, err := dao.StoreCustomerApply.ListLeftJoinSellerStoreBase(ctx, query)
	if err != nil {
		return nil, err
	}

	out := &model.BuyerCustomerApplyListOutput{
		Items:   make([]*model.BuyerCustomerApplyVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}
	if len(res.Items) == 0 {
		return out, nil
	}
	storeIds := make([]uint, 0)
	for i := range res.Items {
		vo := model.BuyerCustomerApplyVo{
			StoreCustomerApply: *res.Items[i],
		}
		out.Items = append(out.Items, &vo)
		storeIds = append(storeIds, vo.StoreId)
	}
	mp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return nil, errStoreBase
	}

	mpInfo, errStoreInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, storeIds)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}

	for i := range out.Items {
		if _, ok := mp[out.Items[i].StoreId]; ok {
			out.Items[i].SellerStore = mp[out.Items[i].StoreId]
		}
		if _, ok := mpInfo[out.Items[i].StoreId]; ok {
			out.Items[i].SellerStoreInfo = mpInfo[out.Items[i].StoreId]
		}
	}
	return out, nil
}
