package store

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/consts"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreBase struct{}

func init() {
	service.RegisterStoreBase(NewStoreBase())
}

func NewStoreBase() *sStoreBase {
	return &sStoreBase{}
}

// Get 读取用户优惠券
func (s *sStoreBase) Get(ctx context.Context, id any) (out *entity.StoreBase, err error) {
	return dao.StoreBase.Get(ctx, id)
}

// Gets 读取用户优惠券
func (s *sStoreBase) Gets(ctx context.Context, id any) (out []*entity.StoreBase, err error) {
	return dao.StoreBase.Gets(ctx, id)
}
func (s *sStoreBase) Find(ctx context.Context, in *model.StoreBaseListInput) (out []*entity.StoreBase, err error) {
	out, err = dao.StoreBase.Find(ctx, in)
	return
}

func (s *sStoreBase) List(ctx context.Context, in *model.StoreBaseListInput) (out *model.StoreBaseListOutput, err error) {
	out, err = dao.StoreBase.List(ctx, in)

	return out, err
}

func (s *sStoreBase) Remove(ctx context.Context, id any) (err error) {
	_, err = dao.StoreBase.Remove(ctx, id)

	if err != nil {
		return err
	}

	return err
}

// GetDefaultLoginStore 获取默认登录店铺
func (s *sStoreBase) GetDefaultLoginStore(ctx context.Context, id any) (out *entity.StoreBase, err error) {
	query := &model.StoreBaseListInput{}
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.StoreBase.Columns().StoreType,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: dao.StoreBase.Columns().StoreId,
	})
	query.WhereExt = append(query.WhereExt, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreId,
		Val:    id,
		Symbol: ml.IN,
	})
	query.Size = 1

	list, errList := dao.StoreBase.Find(ctx, query)
	if errList != nil {
		return nil, errList
	}
	if len(list) == 0 {
		return nil, gerror.New("店铺不存在")
	}

	return list[0], nil
}

// GetDefaultStore 获取默认登录店铺
func (s *sStoreBase) GetDefaultStore(ctx context.Context, userId uint) (out *entity.StoreBase, err error) {
	rc, errRC := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{
			UserId: userId,
		},
	})
	if errRC != nil {
		return nil, errRC
	}
	if len(rc) == 0 {
		return nil, nil
	}
	storeIds := make([]uint, 0, len(rc))
	for i := range rc {
		storeIds = append(storeIds, rc[i].StoreId)
	}

	return s.GetDefaultLoginStore(ctx, storeIds)
}

// DoCreate 创建店铺
func (s *sStoreBase) DoCreate(ctx context.Context, in *model.StoreCreateInput) (storeId uint, err error) {
	store := &do.StoreBase{
		StoreName:   in.StoreName,
		StoreLogo:   in.StoreLogo,
		StoreType:   in.StoreType,
		StoreIsOpen: true,
	}
	id, errStoreBase := dao.StoreBase.Add(ctx, store)
	if errStoreBase != nil {
		return 0, errStoreBase
	}
	storeId = gconv.Uint(id)
	storeInfo := &do.StoreInfo{
		StoreId:          storeId,
		StoreStateId:     consts.StoreStateNoAudit,
		CreatorStoreId:   in.CreatorStoreId,
		CertifierStoreId: in.CertifierStoreId,
		OwnerUserId:      in.OwnerUserId,
	}
	if errScan := gconv.Scan(in, &storeInfo); errScan != nil {
		return 0, errScan
	}
	if _, errStoreInfo := service.StoreInfo().Add(ctx, storeInfo); errStoreInfo != nil {
		return 0, errStoreInfo
	}
	if errInitRoles := service.StoreRole().InitRoles(ctx, storeId, in.StoreType); errInitRoles != nil {
		return 0, errInitRoles
	}

	if errInitStorePoints := service.StoreResource().InitStorePoints(ctx, storeId); errInitStorePoints != nil {
		return 0, errInitStorePoints
	}
	if errInitStoreBalance := service.StoreBank().InitOnlineBalance(ctx, &model.StoreBankInitOfflineBalanceInput{
		StoreId: storeId,
		UserId:  in.OwnerUserId,
	}); errInitStoreBalance != nil {
		return 0, errInitStoreBalance
	}
	if errInitStoreOffline := service.StoreBank().InitOffline(ctx, &model.StoreBankInitOfflineInput{
		StoreId: storeId,
		UserId:  in.OwnerUserId,
	}); errInitStoreOffline != nil {
		return 0, errInitStoreOffline
	}
	// 集团人员创建店铺
	// 绑定店铺到集团
	myStoreType := service.BizCtx().GetStoreTpe(ctx)
	if myStoreType == consts.StoreTypeBuyerGroup {
		if in.StoreType == consts.StoreTypeBuyer {
			_, errStoreCompany := service.StoreCompany().Add(ctx, &do.StoreCompany{
				CompanyStoreId: service.BizCtx().GetStoreId(ctx),
				StoreGroupId:   service.BizCtx().GetStoreGroupId(ctx),
				StoreId:        storeId,
			})
			if errStoreCompany != nil {
				return 0, errStoreCompany
			}
		}
	}
	_, err = dao.WarehouseBase.Ctx(ctx).OmitEmptyData().Insert(&do.WarehouseBase{
		StoreId:   storeId,
		Name:      "默认仓库",
		Number:    "00001",
		Enable:    1,
		IsDefault: 1,
	})
	if err != nil {
		return 0, err
	}

	return storeId, nil
}

// Add 创建店铺
func (s *sStoreBase) Add(ctx context.Context, input *model.StoreCreateInput) (storeId uint, err error) {
	err = dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		oldStore, errGetByName := service.StoreBase().GetByName(ctx, input.StoreName, input.StoreType)
		if errGetByName != nil {
			return errGetByName
		}
		if oldStore != nil {
			return gerror.NewCode(code.StoreNameRepeat)
		}
		newStoreId, errDoCreate := s.DoCreate(ctx, input)
		storeId = gconv.Uint(newStoreId)
		if errDoCreate != nil {
			return errDoCreate
		}
		return nil
	})
	return storeId, err
}

// Edit 创建店铺
func (s *sStoreBase) Edit(ctx context.Context, in *model.StoreEditInput) (err error) {
	err = dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		store := &do.StoreBase{
			StoreName: in.StoreName,
			StoreLogo: in.StoreLogo,
		}
		_, errStoreBase := dao.StoreBase.Edit(ctx, in.StoreId, store)
		if errStoreBase != nil {
			return errStoreBase
		}

		storeInfo := &do.StoreInfo{
			StoreId: in.StoreId,
		}
		if errScan := gconv.Scan(in, &storeInfo); errScan != nil {
			return errScan
		}
		if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
			return errStoreInfo
		}

		return nil
	})
	return
}

// DisableStore 禁用店铺
func (s *sStoreBase) DisableStore(ctx context.Context, id any) (err error) {
	_, err = dao.StoreBase.Edit(ctx, id, &do.StoreBase{StoreIsOpen: false})
	return err
}

// EnableStore 启用店铺
func (s *sStoreBase) EnableStore(ctx context.Context, id any) (err error) {
	_, err = dao.StoreBase.Edit(ctx, id, &do.StoreBase{StoreIsOpen: true})
	return err
}

// GetByName 查询数据
func (s *sStoreBase) GetByName(ctx context.Context, name any, storeType model.StoreTypeEnum) (out *entity.StoreBase, err error) {
	out, err = dao.StoreBase.FindOne(ctx, &model.StoreBaseListInput{
		Where: do.StoreBase{
			StoreName: name,
			StoreType: storeType,
		},
	})
	return out, err
}

// DoBuyerAudit 认证店铺
func (s *sStoreBase) DoBuyerAudit(ctx context.Context, in *model.BuyerStoreAuditInput) (err error) {
	store := &do.StoreBase{
		StoreName: in.StoreName,
		StoreLogo: in.StoreLogo,
	}
	_, errStoreBase := dao.StoreBase.Edit(ctx, in.StoreId, store)
	if errStoreBase != nil {
		return errStoreBase
	}

	storeInfo := &do.StoreInfo{
		StoreId: in.StoreId,
	}
	if errScan := gconv.Scan(in, &storeInfo); errScan != nil {
		return errScan
	}
	in.AuditBuyerStore.LegalName = in.CompanyLegalPerson
	in.AuditBuyerStore.LegalLicenceNo = in.CompanyIdcard
	storeInfo.CompanyExpInfo = gconv.String(in.AuditBuyerStore)
	storeInfo.StoreStateId = consts.StoreStateWaitAudit
	if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
		return errStoreInfo
	}

	return nil
}

// BuyerAudit 认证店铺
func (s *sStoreBase) BuyerAudit(ctx context.Context, in *model.BuyerStoreAuditInput) (err error) {
	err = dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return s.DoBuyerAudit(ctx, in)
	})
	return
}

// GetStoreBaseVoMap 获取店铺基本信息Map
func (s *sStoreBase) GetStoreBaseVoMap(ctx context.Context, storeIds []uint) (map[uint]*model.StoreBaseVo, error) {

	store, errStore := s.Find(ctx, &model.StoreBaseListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreBase.Columns().StoreId,
					Val:    array.ArrayUnique(storeIds),
					Symbol: ml.EQ,
				},
			},
		},
	})
	if errStore != nil {
		return nil, errStore
	}
	ret := make(map[uint]*model.StoreBaseVo, len(storeIds))
	for i := range store {
		ret[store[i].StoreId] = &model.StoreBaseVo{
			StoreId:      store[i].StoreId,
			StoreName:    store[i].StoreName,
			StoreGradeId: store[i].StoreGradeId,
			StoreLogo:    store[i].StoreLogo,
			StoreType:    store[i].StoreType,
		}
	}
	return ret, nil
}

// GetStoreDetail 店铺管理，获取我管理的店铺
func (s *sStoreBase) GetStoreDetail(ctx context.Context, id any) (out *model.MyStoreInfoDetailVo, err error) {
	out = &model.MyStoreInfoDetailVo{}
	storeInfo, errStoreInfo := service.StoreInfo().Get(ctx, id)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}
	storeBase, errGet := s.Get(ctx, id)
	if errGet != nil {
		return nil, errGet
	}
	if errScan := gconv.Scan(storeBase, &out.StoreBaseVo); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(storeInfo, &out.StoreInfo); errScan != nil {
		return nil, errScan
	}

	return out, nil
}

// GetMyStoreList 店铺管理，获取我管理的店铺
func (s *sStoreBase) GetMyStoreList(ctx context.Context, in *model.StoreVoInput) (out *model.GlobalStoreListOutput, err error) {
	ids := service.StoreCompany().GetIdsBelongToStore(
		ctx,
		service.BizCtx().GetStoreId(ctx),
		service.BizCtx().GetStoreGroupId(ctx),
	)
	query := &model.StoreBaseListInput{
		BaseList: in.BaseList,
	}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreId, Val: ids, Symbol: ml.IN,
	})

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreType,
		Val:    []model.StoreTypeEnum{consts.StoreTypeBuyer, consts.StoreTypeSeller},
		Symbol: ml.IN,
	})

	if !g.IsEmpty(in.Search) {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: dao.StoreBase.Columns().StoreName, Val: in.Search, Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreBase.Columns().CreatedAt, Val: in.StartTime, Symbol: ml.GE,
		})
	}

	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreBase.Columns().CreatedAt, Val: in.EndTime, Symbol: ml.LT,
		})
	}
	list, errList := s.List(ctx, query)
	if errList != nil {
		return nil, errList
	}
	out = &model.GlobalStoreListOutput{
		Items:   make([]*model.StoreVo, 0),
		Page:    list.Page,
		Total:   list.Total,
		Records: list.Records,
		Size:    list.Size,
	}
	storeInfos, errStoreInfo := service.StoreInfo().Gets(ctx, ids)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}
	for i := range list.Items {
		vo := &model.StoreVo{}
		if errScan := gconv.Scan(list.Items[i], &vo.StoreBaseVo); errScan != nil {
			return nil, errScan
		}
		for j := range storeInfos {
			if storeInfos[j].StoreId == vo.StoreId {
				if errScan := gconv.Scan(storeInfos[j], &vo.StoreInfo); errScan != nil {
					return nil, errScan
				}
				break
			}
		}
		out.Items = append(out.Items, vo)
	}

	return out, nil
}

// GetCoSellerOfBuyerList 获取合作供应商列表
func (s *sStoreBase) GetCoSellerOfBuyerList(ctx context.Context, in *model.GlobalCoStoreInput) (out *model.GlobalCoStoreListOutput, err error) {
	info, err := service.StoreInfo().Get(ctx, in.StoreId)
	if err != nil {
		return nil, err
	}
	query := &model.StoreBaseListInput{
		BaseList: in.BaseList,
	}

	out = &model.GlobalCoStoreListOutput{
		Items: make([]*model.GlobalCoStore, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	m := dao.StoreBase.Ctx(ctx).As("sb").InnerJoin(dao.StoreInfo.Table(), "si", "si.store_id = sb.store_id").
		Where("sb."+dao.StoreBase.Columns().StoreType, consts.StoreTypeSeller)
	if !g.IsEmpty(in.Search) {
		m = m.Where(
			g.Model().Builder().WhereOr(
				g.Model().Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%"),
			).WhereOr(
				g.Model().Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%"),
			),
		)
	}
	q1 := g.Model().Builder()
	if model.VisibleScopeEnum(info.VisibleScope) != consts.VisibleScopeAll {
		q1 = q1.WhereOr(
			g.Model().Builder().WhereIn("si."+dao.StoreInfo.Columns().StoreId,
				dao.StoreCustomer.Ctx(ctx).
					Fields(dao.StoreCustomer.Columns().StoreId).
					WhereOr(dao.StoreCustomer.Columns().BuyerStoreId, in.StoreId),
			),
		)
	}
	if model.VisibleScopeEnum(info.VisibleScope) == consts.VisibleScopeSelf {
		q1 = q1.WhereOr(
			g.Model().Builder().Where("si."+dao.StoreInfo.Columns().StoreId, info.CertifierStoreId),
		)
	}
	if model.VisibleScopeEnum(info.VisibleScope) == consts.VisibleScopeGroup {
		q1 = q1.WhereOr(
			g.Model().Builder().Where("si."+dao.StoreInfo.Columns().StoreId, info.CertifierStoreId),
		).WhereOr(
			g.Model().Builder().WhereIn("si."+dao.StoreInfo.Columns().StoreId,
				dao.StoreCustomerScope.Ctx(ctx).
					Fields(dao.StoreCustomerScope.Columns().ScopeVal).
					WhereOr(dao.StoreCustomerScope.Columns().BuyerStoreId, in.StoreId),
			),
		)
	}

	m = m.Where(q1).Where(query.Where).OmitNil()
	m = ml.BuildWhere(m, query.WhereLike, query.WhereExt)

	leftJoinStoreCustomer := "sc.store_id = sb.store_id"
	leftJoinStoreCustomerApply := "ca.store_id = sb.store_id and ca.apply_type = 'b2s' and ca.apply_state = 10"
	if !g.IsEmpty(in.StoreId) {
		leftJoinStoreCustomer += fmt.Sprintf(" AND sc.buyer_store_id = %d", in.StoreId)
		leftJoinStoreCustomerApply += fmt.Sprintf(" AND ca.buyer_store_id = %d", in.StoreId)
	}
	m1 := m.LeftJoin(dao.StoreCustomer.Table(), "sc", leftJoinStoreCustomer).
		LeftJoin(dao.StoreCustomerApply.Table(), "ca", leftJoinStoreCustomerApply).
		Fields("sb.*,COALESCE(count(sc.customer_id),0)>0 as is_customer,COALESCE(count(ca.apply_id),0)>0 as is_apply").
		Group("sb.store_id").
		OrderDesc("is_customer").
		OrderDesc("is_apply").Page(query.Page, query.Size)

	if in.IsHideCustomer {
		m1 = m1.Having("COALESCE ( COUNT ( sc.customer_id ), 0 ) = 0 ")
		m = m.LeftJoin(dao.StoreCustomer.Table(), "sc", leftJoinStoreCustomer).
			LeftJoin(dao.StoreCustomerApply.Table(), "ca", leftJoinStoreCustomerApply).
			Group("sb.store_id").
			Having("COALESCE ( COUNT ( sc.customer_id ), 0 ) = 0")
	}
	// 查询记录总数
	count, err1 := m.Count()
	if err1 != nil {
		return out, err1
	}
	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))
	if out.Total == 0 {
		return out, nil
	}

	// 排序
	m1 = ml.BuildOrder(m1, query.Sidx, query.Sort)
	// 对象转换
	if err := m1.Scan(&out.Items); err != nil {
		return out, err
	}

	storeIds := make([]uint, 0)
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].StoreId)
	}

	storeInfos, errStoreInfo := service.StoreInfo().Gets(ctx, storeIds)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}

	for _, vo := range out.Items {
		for j := range storeInfos {
			if storeInfos[j].StoreId == vo.StoreId {
				if errScan := gconv.Scan(storeInfos[j], &vo.StoreInfo); errScan != nil {
					return nil, errScan
				}
				break
			}
		}
	}

	return out, nil
}

//SELECT
//  *
//FROM
//  shop_store_info AS si
//WHERE
//  si.visible_scope = 'ALL'
//  OR ( si.visible_scope = 'SELF' AND si.certifier_store_id = 1060 )
//  OR (
//    si.visible_scope = 'GROUP'
//    AND si.store_id IN ( SELECT buyer_store_id FROM shop_store_customer_scope AS cs WHERE cs.scope_val = 1060 OR cs.store_id = 1060 )
//  )

// GetCoBuyerOfSellerList 获取合作采购商列表
func (s *sStoreBase) GetCoBuyerOfSellerList(ctx context.Context, in *model.GlobalCoStoreInput) (out *model.GlobalCoStoreListOutput, err error) {
	query := &model.StoreBaseListInput{
		BaseList: in.BaseList,
	}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "sb." + dao.StoreBase.Columns().StoreType,
		Val:    []model.StoreTypeEnum{consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup},
		Symbol: ml.IN,
	})
	if !g.IsEmpty(in.Search) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder()
				m = m.WhereOr(
					q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%"),
				)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
			m := q.Builder().WhereOr(
				q.Builder().Where("si."+dao.StoreInfo.Columns().VisibleScope, consts.VisibleScopeAll),
			).WhereOr(
				q.Builder().Where("si."+dao.StoreInfo.Columns().VisibleScope, consts.VisibleScopeSelf).
					Where("si."+dao.StoreInfo.Columns().CertifierStoreId, in.StoreId),
			).WhereOr(
				q.Builder().Where("si."+dao.StoreInfo.Columns().VisibleScope, consts.VisibleScopeGroup).
					WhereIn("si."+dao.StoreInfo.Columns().StoreId,
						dao.StoreCustomerScope.Ctx(ctx).
							Fields(dao.StoreCustomerScope.Columns().BuyerStoreId).
							WhereOr(dao.StoreCustomerScope.Columns().ScopeVal, in.StoreId).
							WhereOr(dao.StoreCustomerScope.Columns().StoreId, in.StoreId),
					),
			).WhereOr(
				q.Builder().WhereIn("si."+dao.StoreInfo.Columns().StoreId,
					dao.StoreCustomer.Ctx(ctx).
						Fields(dao.StoreCustomer.Columns().BuyerStoreId).
						WhereOr(dao.StoreCustomer.Columns().StoreId, in.StoreId),
				),
			)
			return q.Where(m)
		}),
		Symbol: ml.FIND_Func,
	})

	list, errList := s.listLeftJoinStoreBase(ctx, query)
	if errList != nil {
		return nil, errList
	}
	out = &model.GlobalCoStoreListOutput{}
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}

	storeIds := make([]uint, 0)
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].StoreId)
	}
	customer, errCustomer := dao.StoreCustomer.Find(ctx, &do.StoreCustomerListInput{
		Where: do.StoreCustomer{
			StoreId:      in.StoreId,
			BuyerStoreId: storeIds,
		},
	})
	if errCustomer != nil {
		return nil, errCustomer
	}

	apply, errStoreCustomerApply := dao.StoreCustomerApply.Find(ctx, &do.StoreCustomerApplyListInput{
		Where: do.StoreCustomerApply{
			StoreId:      in.StoreId,
			BuyerStoreId: storeIds,
			ApplyType:    consts.ApplyTypeS2B,
			ApplyState:   []model.ApplyStateEnum{consts.ApplyStateApply},
		},
	})
	if errStoreCustomerApply != nil {
		return nil, errStoreCustomerApply
	}
	for i := range out.Items {
		for j := range customer {
			if out.Items[i].StoreId == customer[j].BuyerStoreId {
				out.Items[i].IsCustomer = true
				break
			}
		}
		for j := range apply {
			if out.Items[i].StoreId == apply[j].BuyerStoreId {
				out.Items[i].IsApply = true
				break
			}
		}
	}
	storeInfos, errStoreInfo := service.StoreInfo().Gets(ctx, storeIds)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}

	for _, vo := range out.Items {
		for j := range storeInfos {
			if storeInfos[j].StoreId == vo.StoreId {
				if errScan := gconv.Scan(storeInfos[j], &vo.StoreInfo); errScan != nil {
					return nil, errScan
				}
				break
			}
		}
	}
	return out, nil
}

// listLeftJoinStoreBase 分页读取
func (s *sStoreBase) listLeftJoinStoreBase(ctx context.Context, in *model.StoreBaseListInput) (out *model.StoreBaseListOutput, err error) {
	query := dao.StoreBase.Ctx(ctx).As("sb").InnerJoin(dao.StoreInfo.Table(), "si", "si.store_id = sb.store_id")

	query = query.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.StoreBaseListOutput{
		Items: make([]*entity.StoreBase, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Page(in.Page, in.Size).Fields("sb.*")

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

func (s *sStoreBase) GetGlobalStoreList(ctx context.Context, in *model.GlobalStoreInput) (out *model.GlobalStoreListOutput, err error) {
	query := &model.StoreBaseListInput{
		BaseList: in.BaseList,
	}
	if !g.IsEmpty(in.StoreType) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    in.StoreType,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.Search) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder()
				m = m.WhereOr(
					q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%"),
				)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().CreatedAt, Val: in.StartTime, Symbol: ml.GE,
		})
	}

	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().CreatedAt, Val: in.EndTime, Symbol: ml.LT,
		})
	}

	if !g.IsEmpty(in.NotInStoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreId,
			Val:    in.NotInStoreId,
			Symbol: ml.NOT_IN,
		})
	}
	list, errList := s.listLeftJoinStoreBase(ctx, query)
	if errList != nil {
		return nil, errList
	}
	out = &model.GlobalStoreListOutput{
		Items:   make([]*model.StoreVo, 0),
		Page:    list.Page,
		Total:   list.Total,
		Records: list.Records,
		Size:    list.Size,
	}
	if len(list.Items) == 0 {
		return out, nil
	}
	storeIds := make([]uint, 0)
	for i := range list.Items {
		storeIds = append(storeIds, list.Items[i].StoreId)
	}
	storeInfos, errStoreInfo := service.StoreInfo().Gets(ctx, storeIds)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}

	for i := range list.Items {
		vo := &model.StoreVo{}
		if errScan := gconv.Scan(list.Items[i], &vo.StoreBaseVo); errScan != nil {
			return nil, errScan
		}
		for j := range storeInfos {
			if storeInfos[j].StoreId == vo.StoreId {
				if errScan := gconv.Scan(storeInfos[j], &vo.StoreInfo); errScan != nil {
					return nil, errScan
				}
				break
			}
		}

		out.Items = append(out.Items, vo)
	}

	return out, nil
}

// SearchStore 查询店铺,根据关注的数量排序
func (s *sStoreBase) SearchStore(ctx context.Context, in *model.SearchStoreListInput) (out *model.SearchStoreListOutput, err error) {
	return NewSearchStoreLogic(in).Do(ctx)
}

// SearchFavoritesStore 查询我关注的店铺,根据关注的数量排序
func (s *sStoreBase) SearchFavoritesStore(ctx context.Context, in *model.SearchFavoritesListInput) (out *model.SearchStoreListOutput, err error) {
	query := &model.StoreBaseListInput{
		BaseList: in.BaseList,
	}

	query.BaseList.Sidx = ""

	if in.Search != "" {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sf." + dao.StoreFavorites.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sf." + dao.StoreFavorites.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if !g.IsEmpty(in.StoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sf." + dao.StoreFavorites.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.StoreType) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sf." + dao.StoreFavorites.Columns().StoreType,
			Val:    in.StoreType,
			Symbol: ml.EQ,
		})
	}

	if in.FStoreType == consts.StoreTypeSeller {
		// 查询供应商，并计算被采购商关注的数量
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sf." + dao.StoreFavorites.Columns().FStoreType,
			Val:    consts.StoreTypeSeller,
			Symbol: ml.EQ,
		})
	} else {
		// 查询采购商，并计算被供应商关注的数量
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sf." + dao.StoreFavorites.Columns().FStoreType,
			Val:    []model.StoreTypeEnum{consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup},
			Symbol: ml.IN,
		})
	}
	out, errListSellerByBuyerFav := dao.StoreBase.ListFavStoreAndStatByFavNum(ctx, query)
	if errListSellerByBuyerFav != nil {
		return nil, errListSellerByBuyerFav
	}

	return out, nil
}

// GetRecommendedBuyerList 获取平台推荐的采购商
func (s *sStoreBase) GetRecommendedBuyerList(ctx context.Context, in *model.SearchStoreListInput) (out *model.SearchStoreListOutput, err error) {
	ids := service.ConfigBase().GetRecommendedBuyerStore(ctx)
	storeIds := make([]uint, 0)

	if len(ids) != 0 {
		for _, id := range ids {
			if id == service.BizCtx().GetStoreId(ctx) {
				continue
			}
			storeIds = append(storeIds, id)
		}
	}
	if len(storeIds) == 0 {
		return &model.SearchStoreListOutput{
			Items:   make([]*model.SearchStoreVo, 0),
			Page:    in.Page,
			Total:   0,
			Records: 0,
			Size:    in.Size,
		}, nil
	}
	in.StoreId = storeIds
	in.StoreType = consts.StoreTypeBuyer
	in.FStoreType = consts.StoreTypeSeller

	in.ShowFavoriteFlag = true
	in.ShowStoreInfoFlag = false
	in.Sidx = "favorite_num"
	return s.SearchStore(ctx, in)
}

// GetRecommendedSellerList 获取平台推荐的供应商
func (s *sStoreBase) GetRecommendedSellerList(ctx context.Context, in *model.SearchStoreListInput) (out *model.SearchStoreListOutput, err error) {
	ids := service.ConfigBase().GetRecommendedSellerStore(ctx)
	if len(ids) == 0 {
		return &model.SearchStoreListOutput{
			Items:   make([]*model.SearchStoreVo, 0),
			Page:    in.Page,
			Total:   0,
			Records: 0,
			Size:    in.Size,
		}, nil
	}
	in.StoreId = ids
	in.StoreType = consts.StoreTypeSeller
	in.FStoreType = consts.StoreTypeBuyer
	in.ShowFavoriteFlag = true
	in.ShowStoreInfoFlag = false
	in.Sidx = "favorite_num"
	return s.SearchStore(ctx, in)
}

// GetSellerInfoForBuyer 供应商店铺信息
func (s *sStoreBase) GetSellerInfoForBuyer(ctx context.Context, storeId uint) (out *model.BuyerStoreInfo, err error) {
	in := &model.SearchStoreListInput{}
	in.StoreId = []uint{storeId}

	in.StoreType = consts.StoreTypeSeller
	in.FStoreType = consts.StoreTypeBuyer
	in.ShowFavoriteFlag = true
	in.ShowStoreInfoFlag = true
	in.Sidx = "favorite_num"
	res, err := s.SearchStore(ctx, in)
	if err != nil {
		return nil, err
	}
	out = &model.BuyerStoreInfo{}
	if len(res.Items) == 0 {
		return nil, gerror.New("店铺不存在")
	}
	out.SearchStoreVo = *res.Items[0]
	return out, nil
}

// GetBuyerInfoForBuyer 采购商店铺信息
func (s *sStoreBase) GetBuyerInfoForBuyer(ctx context.Context, storeId uint) (out *model.BuyerStoreInfo, err error) {
	in := &model.SearchStoreListInput{}
	in.StoreId = []uint{storeId}

	in.StoreType = consts.StoreTypeBuyer
	in.FStoreType = consts.StoreTypeSeller
	in.ShowFavoriteFlag = true
	in.ShowStoreInfoFlag = true
	in.Sidx = "favorite_num"
	res, err := s.SearchStore(ctx, in)
	if err != nil {
		return nil, err
	}
	out = &model.BuyerStoreInfo{}
	if len(res.Items) == 0 {
		return nil, gerror.New("店铺不存在")
	}
	out.SearchStoreVo = *res.Items[0]
	return out, nil
}

// IsCompany 集团
func (s *sStoreBase) IsCompany(ctx context.Context, storeType model.StoreTypeEnum) bool {
	if storeType == consts.StoreTypeBuyerGroup {
		return true
	}
	return false
}

type (
	SearchStoreLogic struct {
		in *model.SearchStoreListInput
	}
)

func NewSearchStoreLogic(in *model.SearchStoreListInput) *SearchStoreLogic {
	return &SearchStoreLogic{in: in}
}

func (t *SearchStoreLogic) Do(ctx context.Context) (out *model.SearchStoreListOutput, err error) {
	out, err = t.getList(ctx)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (t *SearchStoreLogic) getList(ctx context.Context) (out *model.SearchStoreListOutput, err error) {

	switch t.in.Sidx {
	case "favorite_num":

		return t.getListByFavoriteNum(ctx)

	case "created_at":

		return t.getListByCreatedAt(ctx)

	}
	return t.getListByCreatedAt(ctx)
}

// buildCommonQuery 构建公共查询条件
func (t *SearchStoreLogic) buildCommonQuery(ctx context.Context, query *model.StoreBaseListInput, prefix string) {
	if t.in.Search != "" {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: prefix + dao.StoreBase.Columns().StoreName,
			Val:    "%" + t.in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(t.in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.StoreBase.Columns().CreatedAt,
			Val:    t.in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(t.in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.StoreBase.Columns().CreatedAt,
			Val:    t.in.EndTime,
			Symbol: ml.LT,
		})
	}
	if !g.IsEmpty(t.in.StoreId) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.StoreBase.Columns().StoreId,
			Val:    t.in.StoreId,
			Symbol: ml.IN,
		})
	}
}

// buildFavoriteNumQuery 构建被关注数量查询条件
func (t *SearchStoreLogic) buildFavoriteNumQuery(ctx context.Context, query *model.StoreBaseListInput) {
	if g.IsEmpty(t.in.StoreType) {
		t.in.StoreType = consts.StoreTypeSeller
	}
	if t.in.StoreType == consts.StoreTypeSeller {
		// 查询供应商，并计算被采购商关注的数量
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    consts.StoreTypeSeller,
			Symbol: ml.EQ,
		})
	} else {
		// 查询商关注，并计算被供应商关注的数量
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    []model.StoreTypeEnum{consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup},
			Symbol: ml.IN,
		})

	}
}

// getListByFavoriteNum 根据被关注数量排序
func (t *SearchStoreLogic) getListByFavoriteNum(ctx context.Context) (out *model.SearchStoreListOutput, err error) {
	query := &model.StoreBaseListInput{
		BaseList: t.in.BaseList,
	}

	query.BaseList.Sidx = ""
	t.buildCommonQuery(ctx, query, "sb.")

	t.buildFavoriteNumQuery(ctx, query)

	if t.in.StoreType == consts.StoreTypeSeller {
		service.StoreCustomer().InjectSellerStoreIdsOfBuyerFromCtx(
			ctx,
			&query.BaseList.WhereExt,
			"sb."+dao.StoreBase.Columns().StoreId,
		)
	}

	out, err = dao.StoreBase.ListAndStatByFavNum(ctx, query)
	if err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].StoreId)

	}
	storeBaseVoMap, errGetStoreBaseVoMap := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errGetStoreBaseVoMap != nil {
		return nil, errGetStoreBaseVoMap
	}

	for i := range out.Items {
		if _, ok := storeBaseVoMap[out.Items[i].StoreId]; ok {
			out.Items[i].StoreBaseVo = *storeBaseVoMap[out.Items[i].StoreId]
		}
	}

	if t.in.ShowStoreInfoFlag {
		if err := t.injectStoreInfo(ctx, out); err != nil {
			return nil, err
		}
	}
	if err := t.injectIsFavorite(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// getListByCreatedAt 根据创建时间排序
func (t *SearchStoreLogic) getListByCreatedAt(ctx context.Context) (out *model.SearchStoreListOutput, err error) {
	query := &model.StoreBaseListInput{
		BaseList: t.in.BaseList,
	}

	query.BaseList.Sidx = "created_at"
	t.buildCommonQuery(ctx, query, "")

	if t.in.StoreType == consts.StoreTypeSeller {
		service.StoreCustomer().InjectSellerStoreIdsOfBuyerFromCtx(
			ctx,
			&query.BaseList.WhereExt,
			dao.StoreBase.Columns().StoreId,
		)
	}
	res, errList := dao.StoreBase.List(ctx, query)
	if errList != nil {
		return nil, errList
	}

	out = &model.SearchStoreListOutput{
		Items:   make([]*model.SearchStoreVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}

	for i := range res.Items {
		vo := model.SearchStoreVo{}
		if err := gconv.Scan(res.Items[i], &vo); err != nil {
			return nil, err
		}

		out.Items = append(out.Items, &vo)
	}
	if t.in.ShowStoreInfoFlag {
		if err := t.injectStoreInfo(ctx, out); err != nil {
			return nil, err
		}
	}
	if t.in.ShowFavoriteFlag {
		if err := t.injectIsFavorite(ctx, out); err != nil {
			return nil, err
		}
		if err := t.injectFavoriteNum(ctx, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// injectStoreInfo 注入店铺信息
func (t *SearchStoreLogic) injectStoreInfo(ctx context.Context, in *model.SearchStoreListOutput) error {
	if len(in.Items) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		storeIds = append(storeIds, in.Items[i].StoreId)

	}

	storeInfo, errStoreInfo := service.StoreInfo().Gets(ctx, storeIds)
	if errStoreInfo != nil {
		return errStoreInfo
	}

	for i := range in.Items {
		for k := range storeInfo {
			if storeInfo[k].StoreId != in.Items[i].StoreId {
				continue
			}
			if err := gconv.Scan(storeInfo[k], &in.Items[i].StoreInfo); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

// injectIsFavorite 注入是否收藏
func (t *SearchStoreLogic) injectIsFavorite(ctx context.Context, in *model.SearchStoreListOutput) error {
	if len(in.Items) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		storeIds = append(storeIds, in.Items[i].StoreId)

	}

	favStores, errFav := service.StoreFavorites().Find(ctx, &model.StoreFavoritesListInput{
		Where: do.StoreFavorites{
			StoreId:  service.BizCtx().GetStoreId(ctx),
			FStoreId: storeIds,
		},
	})
	if errFav != nil {
		return errFav
	}

	for i := range in.Items {
		for k := range favStores {
			if favStores[k].FStoreId == int64(in.Items[i].StoreId) {
				in.Items[i].IsFavorite = true
			}
		}
	}
	return nil
}

// injectFavoriteNum 注入收藏数量
func (t *SearchStoreLogic) injectFavoriteNum(ctx context.Context, in *model.SearchStoreListOutput) error {
	if len(in.Items) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		storeIds = append(storeIds, in.Items[i].StoreId)

	}

	query := &model.StoreBaseListInput{}
	query.Size = len(storeIds)
	query.Page = 1
	query.BaseList.Sidx = ""

	t.buildCommonQuery(ctx, query, "sb.")

	t.buildFavoriteNumQuery(ctx, query)

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "sb." + dao.StoreBase.Columns().StoreId,
		Val:    storeIds,
		Symbol: ml.IN,
	})

	out, errListAndStatByFavNum := dao.StoreBase.ListAndStatByFavNum(ctx, query)
	if errListAndStatByFavNum != nil {
		return errListAndStatByFavNum
	}

	for i := range in.Items {
		for k := range out.Items {
			if out.Items[k].StoreId == in.Items[i].StoreId {
				in.Items[i].FavoriteNum = out.Items[k].FavoriteNum
			}
		}
	}
	return nil
}

// GetMyStoreListByUser 店铺管理，通过用户ID获取我管理的店铺
func (s *sStoreBase) GetMyStoreListByUser(ctx context.Context) (out *model.StoreVoListByUserOutput, err error) {
	//service.BizCtx().GetUserId(ctx)
	storeId := service.BizCtx().GetStoreId(ctx)
	service.BizCtx().GetStoreTpe(ctx)
	companyId, _ := service.StoreCompany().GetStoreBelongToWhichCompany(ctx, storeId)
	if companyId == 0 {
		//集团或独立店铺，返回老逻辑
		companyId = storeId
	}
	ids := service.StoreCompany().GetIdsBelongToStore(
		ctx,
		companyId,
		service.BizCtx().GetStoreGroupId(ctx),
	)
	query := &model.StoreBaseListInput{}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreId, Val: ids, Symbol: ml.IN,
	})

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreType,
		Val:    []model.StoreTypeEnum{consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup, consts.StoreTypeSeller},
		Symbol: ml.IN,
	})

	list, errList := s.List(ctx, query)
	if errList != nil {
		return nil, errList
	}
	out = &model.StoreVoListByUserOutput{
		Items: make([]*model.StoreVo, 0),
	}
	storeInfos, errStoreInfo := service.StoreInfo().Gets(ctx, ids)
	if errStoreInfo != nil {
		return nil, errStoreInfo
	}
	for i := range list.Items {
		vo := &model.StoreVo{}
		if errScan := gconv.Scan(list.Items[i], &vo.StoreBaseVo); errScan != nil {
			return nil, errScan
		}
		for j := range storeInfos {
			if storeInfos[j].StoreId == vo.StoreId {
				if errScan := gconv.Scan(storeInfos[j], &vo.StoreInfo); errScan != nil {
					return nil, errScan
				}
				break
			}
		}
		out.Items = append(out.Items, vo)
	}

	return out, nil
}

func (s *sStoreBase) GetStatistics(ctx context.Context, in *model.StoreStatisticsInput) (out *model.StoreStatisticsOutput, err error) {
	var sTime int64 = 0
	if in.StartTime != nil {
		sTime = in.StartTime.UnixMilli()
	}

	out = &model.StoreStatisticsOutput{}
	sub := dao.StoreBase.Ctx(ctx)

	var (
		tradeStoreId, infoStoreId, orderIs string
		orderIsConst                       uint
		storeItemQuery                     *gdb.Model
	)

	switch in.StoreType {
	// 采购商
	case consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup:
		sub = sub.Where(dao.StoreBase.Columns().StoreType, g.Slice{consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup})
		tradeStoreId = dao.ConsumeTrade.Columns().BuyerStoreId
		infoStoreId = dao.OrderInfo.Columns().BuyerStoreId
		orderIs = dao.OrderInfo.Columns().OrderIsReceived
		orderIsConst = consts.ORDER_RECEIVE_STATE_NO
		storeItemQuery = dao.StoreCartItem.Ctx(ctx).Fields(dao.StoreCartItem.Columns().StoreId).
			WhereGTE(dao.StoreCartItem.Columns().CreatedAt, in.StartTime).Distinct()
	// 供应商
	case consts.StoreTypeSeller:
		sub = sub.Where(dao.StoreBase.Columns().StoreType, consts.StoreTypeSeller)
		tradeStoreId = dao.ConsumeTrade.Columns().StoreId
		infoStoreId = dao.OrderInfo.Columns().StoreId
		orderIs = dao.OrderInfo.Columns().OrderIsShipped
		orderIsConst = consts.ORDER_SHIPPED_STATE_NO
		storeItemQuery = dao.ProductBase.Ctx(ctx).Fields(dao.ProductBase.Columns().StoreId).Distinct()
	}

	// 公共查询条件变量
	storeIdColumn := dao.StoreBase.Columns().StoreId
	paidIds := s.getStoreIdsByTradePaidTime(ctx, tradeStoreId, sTime)
	orderIds := s.getStoreIdsByOrderCreateTime(ctx, infoStoreId, sTime)
	receivedIds := s.getStoreIdsByOrderReceivedTime(ctx, tradeStoreId, in.StartTime, orderIs, orderIsConst)

	// A类活跃用户数量
	out.AAuCount, err = sub.WhereIn(storeIdColumn, paidIds).Count()
	if err != nil {
		return out, err
	}

	// B类活跃客户数量：下单但未支付 或 收货但未支付未下单
	out.BAuCount, err = s.getActiveUserTypeB(ctx, sub, tradeStoreId, infoStoreId, in.StartTime, orderIs, orderIsConst).Count()
	if err != nil {
		return out, err
	}

	// C类活跃客户数量
	out.CAuCount, err = sub.
		WhereIn(storeIdColumn, storeItemQuery).
		WhereNotIn(storeIdColumn, receivedIds).
		WhereNotIn(storeIdColumn, orderIds).
		WhereNotIn(storeIdColumn, paidIds).
		Count()
	if err != nil {
		return out, err
	}

	// 非活跃客户数量
	out.InAuCount, err = sub.
		WhereNotIn(storeIdColumn, storeItemQuery).
		WhereNotIn(storeIdColumn, receivedIds).
		WhereNotIn(storeIdColumn, orderIds).
		WhereNotIn(storeIdColumn, paidIds).
		Count()
	if err != nil {
		return out, err
	}

	// 未支付客户数量
	out.WithoutPayUserCount, err = sub.WhereNotIn(storeIdColumn, paidIds).Count()
	if err != nil {
		return out, err
	}

	// 新增客户数量
	out.NewUserCount, err = s.getNewUserType(ctx, sub, in.StartTime).Count()
	if err != nil {
		return out, err
	}

	// 总客户数量
	out.TotalUserCount, err = sub.Count()
	if err != nil {
		return out, err
	}

	return out, err
}

func (s *sStoreBase) GetList(ctx context.Context, in *model.StoreManageListInput) (out *model.StoreManageListOutput, err error) {

	var (
		sub     = dao.StoreBase.Ctx(ctx)
		sbTable = dao.StoreBase.Table()
		sbCls   = dao.StoreBase.Columns()
		siTable = dao.StoreInfo.Table()
		siCls   = dao.StoreInfo.Columns()
	)

	// 设置基本查询字段前缀和左连接和按名字筛选
	sub = sub.FieldsPrefix(sbTable, sbCls).FieldsPrefix(siTable, siCls).LeftJoinOnField(siTable, siCls.StoreId)
	if in.StoreNameLike != "" {
		sub = sub.WhereLike(sbCls.StoreName, "%"+in.StoreNameLike+"%")
	}
	if in.StoreIsOpen != nil {
		sub = sub.Where(sbCls.StoreIsOpen, in.StoreIsOpen)
	}
	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	var sTime int64 = 0
	if in.StartTime != nil {
		sTime = in.StartTime.UnixMilli()
	}

	var (
		tradeStoreId, infoStoreId, orderIs string
		orderIsConst                       uint       // orderIsConst 是否有收货/发货
		storeItemQuery                     *gdb.Model // 采购商是否有加采，供应商是否有商品
	)

	switch model.StoreTypeEnum(in.StoreType) {
	// 采购商
	case consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup:
		sub = sub.Where(sbCls.StoreType, g.Slice{consts.StoreTypeBuyer, consts.StoreTypeBuyerGroup})
		tradeStoreId = dao.ConsumeTrade.Columns().BuyerStoreId
		infoStoreId = dao.OrderInfo.Columns().BuyerStoreId
		orderIs = dao.OrderInfo.Columns().OrderIsReceived
		orderIsConst = consts.ORDER_RECEIVE_STATE_NO
		storeItemQuery = dao.StoreCartItem.Ctx(ctx).Fields(dao.StoreCartItem.Columns().StoreId).
			WhereGTE(dao.StoreCartItem.Columns().CreatedAt, in.StartTime).Distinct()
	// 供应商
	case consts.StoreTypeSeller:
		sub = sub.Where(sbCls.StoreType, consts.StoreTypeSeller)
		tradeStoreId = dao.ConsumeTrade.Columns().StoreId
		infoStoreId = dao.OrderInfo.Columns().StoreId
		orderIs = dao.OrderInfo.Columns().OrderIsShipped
		orderIsConst = consts.ORDER_SHIPPED_STATE_NO
		storeItemQuery = dao.ProductBase.Ctx(ctx).Fields(dao.ProductBase.Columns().StoreId).Distinct()
	}

	// 构建活跃用户类型查询
	var activeUserSubQueries []*gdb.Model
	var inActiveUserSubQueries []*gdb.Model

	switch model.UserTypeEnum(in.ActiveUserType) {
	case consts.AActiveUserType:
		activeUserSubQueries = append(activeUserSubQueries, s.getActiveUserTypeA(ctx, tradeStoreId, sTime))
	case consts.BActiveUserType:
		sub = s.getActiveUserTypeB(ctx, sub, tradeStoreId, infoStoreId, in.StartTime, orderIs, orderIsConst)
	case consts.CActiveUserType:
		activeUserSubQueries = s.getActiveUserTypeC(ctx, tradeStoreId, infoStoreId, in.StartTime, orderIs, orderIsConst, storeItemQuery)
	case consts.InactiveUserType:
		inActiveUserSubQueries = s.getInactiveUserType(ctx, tradeStoreId, infoStoreId, in.StartTime, orderIs, orderIsConst, storeItemQuery)
	case consts.WithoutPayUserType:
		inActiveUserSubQueries = append(inActiveUserSubQueries, s.getWithoutPayUserType(ctx, tradeStoreId, sTime))
	case consts.NewUserType:
		sub = s.getNewUserType(ctx, sub, in.StartTime)
	}

	// 应用活跃用户类型查询条件
	for _, sq := range activeUserSubQueries {
		sub = sub.WhereIn(sbCls.StoreId, sq)
	}

	for _, sq := range inActiveUserSubQueries {
		sub = sub.WhereNotIn(sbCls.StoreId, sq)
	}

	out = &model.StoreManageListOutput{
		Items: make([]*model.StoreManageListVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	out1, count, err1 := sub.AllAndCount(false)

	if err1 != nil {
		return out, err1

	}

	out.Records = out1.Len()
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
		}
	}

	// 分页
	sub = sub.Page(in.Page, in.Size)

	if err := sub.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// getStoreIdsByTradePaidTime 获取已支付交易的店铺ID
func (s *sStoreBase) getStoreIdsByTradePaidTime(ctx context.Context, tradeStoreId string, sTime int64) *gdb.Model {
	return dao.ConsumeTrade.Ctx(ctx).Fields(tradeStoreId).
		WhereGTE(dao.ConsumeTrade.Columns().TradePaidTime, sTime).Distinct()
}

// getStoreIdsByOrderCreateTime 获取下单时间的店铺ID
func (s *sStoreBase) getStoreIdsByOrderCreateTime(ctx context.Context, infoStoreId string, sTime int64) *gdb.Model {
	return dao.OrderInfo.Ctx(ctx).Fields(infoStoreId).
		WhereGTE(dao.OrderInfo.Columns().CreateTime, sTime).Distinct()
}

// getStoreIdsByOrderReceivedTime 获取收货时间的店铺ID
func (s *sStoreBase) getStoreIdsByOrderReceivedTime(ctx context.Context, infoStoreId string, sTime *gtime.Time, orderIs string, orderIsConst uint) *gdb.Model {
	return dao.OrderInfo.Ctx(ctx).Fields(infoStoreId).
		Where(orderIs, orderIsConst).
		WhereGTE(dao.OrderInfo.Columns().OrderReceivedTime, sTime).Distinct()
}

// 封装A类活跃用户逻辑
func (s *sStoreBase) getActiveUserTypeA(ctx context.Context, tradeStoreId string, sTime int64) *gdb.Model {
	paidIds := s.getStoreIdsByTradePaidTime(ctx, tradeStoreId, sTime)
	return paidIds
}

// 封装B类活跃用户逻辑
func (s *sStoreBase) getActiveUserTypeB(ctx context.Context, sub *gdb.Model, tradeStoreId string, infoStoreId string, startTime *gtime.Time, orderIs string, orderIsConst uint) *gdb.Model {
	var sTime int64 = 0
	if startTime != nil {
		sTime = startTime.UnixMilli()
	}
	orderIds := s.getStoreIdsByOrderCreateTime(ctx, infoStoreId, sTime)
	paidIds := s.getStoreIdsByTradePaidTime(ctx, tradeStoreId, sTime)

	// withOrder 下单但未支付
	withOrder := sub.Builder().
		WhereIn(dao.StoreBase.Columns().StoreId, orderIds).
		WhereNotIn(dao.StoreBase.Columns().StoreId, paidIds)

	receivedIds := s.getStoreIdsByOrderReceivedTime(ctx, tradeStoreId, startTime, orderIs, orderIsConst)

	// withReceived 有收货但未下单未支付
	withReceived := sub.Builder().
		WhereIn(dao.StoreBase.Columns().StoreId, receivedIds).
		WhereNotIn(dao.StoreBase.Columns().StoreId, orderIds).
		WhereNotIn(dao.StoreBase.Columns().StoreId, paidIds)

	return sub.Where(withOrder.WhereOr(withReceived))
}

// 封装C类活跃用户逻辑
func (s *sStoreBase) getActiveUserTypeC(ctx context.Context, tradeStoreId, infoStoreId string, startTime *gtime.Time, orderIs string, orderIsConst uint, storeItemQuery *gdb.Model) []*gdb.Model {
	var sTime int64 = 0
	if startTime != nil {
		sTime = startTime.UnixMilli()
	}
	orderIds := s.getStoreIdsByOrderCreateTime(ctx, infoStoreId, sTime)
	paidIds := s.getStoreIdsByTradePaidTime(ctx, tradeStoreId, sTime)
	receivedIds := s.getStoreIdsByOrderReceivedTime(ctx, tradeStoreId, startTime, orderIs, orderIsConst)

	activeUserSubQueries := []*gdb.Model{
		storeItemQuery,
		receivedIds,
		orderIds,
		paidIds,
	}

	// 使用NotIn组合这些子查询
	for i, sq := range activeUserSubQueries[1:] {
		activeUserSubQueries[0] = activeUserSubQueries[0].WhereNotIn(dao.StoreBase.Columns().StoreId, sq)
		if i == 0 {
			activeUserSubQueries = activeUserSubQueries[:1] // 只保留第一个作为最终条件
		}
	}

	return activeUserSubQueries
}

// 封装非活跃用户逻辑
func (s *sStoreBase) getInactiveUserType(ctx context.Context, tradeStoreId, infoStoreId string, startTime *gtime.Time, orderIs string, orderIsConst uint, storeItemQuery *gdb.Model) []*gdb.Model {
	var sTime int64 = 0
	if startTime != nil {
		sTime = startTime.UnixMilli()
	}
	orderIds := s.getStoreIdsByOrderCreateTime(ctx, infoStoreId, sTime)
	paidIds := s.getStoreIdsByTradePaidTime(ctx, tradeStoreId, sTime)
	receivedIds := s.getStoreIdsByOrderReceivedTime(ctx, tradeStoreId, startTime, orderIs, orderIsConst)

	inActiveUserSubQueries := []*gdb.Model{
		storeItemQuery,
		receivedIds,
		orderIds,
		paidIds,
	}

	return inActiveUserSubQueries
}

// 封装未支付用户逻辑
func (s *sStoreBase) getWithoutPayUserType(ctx context.Context, tradeStoreId string, sTime int64) *gdb.Model {
	paidIds := s.getStoreIdsByTradePaidTime(ctx, tradeStoreId, sTime)
	return paidIds
}

// 封装新增用户逻辑
func (s *sStoreBase) getNewUserType(ctx context.Context, sub *gdb.Model, startTime *gtime.Time) *gdb.Model {
	return sub.Where(sub.Builder().WhereGTE(dao.StoreBase.Columns().CreatedAt, startTime).
		WhereOr(sub.Builder().
			WhereNotIn(dao.StoreBase.Columns().StoreId, dao.StoreInfo.Ctx(ctx).Fields(dao.StoreInfo.Columns().StoreId).
				Where(dao.StoreInfo.Columns().StoreCertId, consts.StoreCertNoCert).Distinct()).
			WhereGTE(dao.StoreBase.Columns().UpdatedAt, startTime)))
}
