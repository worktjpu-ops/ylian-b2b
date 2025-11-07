package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"yinglianai.com/internal/consts/prms"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type sStoreRole struct{}

func init() {
	service.RegisterStoreRole(NewStoreRole())
}

func NewStoreRole() *sStoreRole {
	return &sStoreRole{}
}

// Gets 读取多条兑换码
func (s *sStoreRole) deal(ctx context.Context, list []*entity.StoreRole) error {
	if len(list) == 0 {
		return nil
	}
	for i := range list {
		err := json.Unmarshal([]byte(list[i].Resource), &list[i].Permissions)
		if err != nil {
			return err
		}
	}
	return nil
}

// Get 查询一条记录
func (s *sStoreRole) Get(ctx context.Context, id any) (out *entity.StoreRole, err error) {
	var entities []*entity.StoreRole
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
func (s *sStoreRole) Gets(ctx context.Context, id any) (list []*entity.StoreRole, err error) {
	list, err = dao.StoreRole.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, list); errDeal != nil {
		return nil, errDeal
	}
	return list, nil
}

// GetByKey 读取多条兑换码
func (s *sStoreRole) GetByKey(ctx context.Context, storeId any, roleKey any) (out *entity.StoreRole, err error) {
	list, errFind := s.Find(ctx, &do.StoreRoleListInput{Where: do.StoreRole{
		RoleKey: roleKey, StoreId: storeId,
	}})
	if errFind != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, list); errDeal != nil {
		return nil, errDeal
	}
	if len(list) > 0 {
		return list[0], nil
	}
	return nil, nil
}

// GetByKeys 读取多条兑换码
func (s *sStoreRole) GetByKeys(ctx context.Context, storeId any, roleKey []string) (out []*entity.StoreRole, err error) {
	list, errFind := s.Find(ctx, &do.StoreRoleListInput{Where: do.StoreRole{
		RoleKey: roleKey, StoreId: storeId,
	}})
	if errFind != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, list); errDeal != nil {
		return nil, errDeal
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreRole) Find(ctx context.Context, in *do.StoreRoleListInput) (out []*entity.StoreRole, err error) {
	out, err = dao.StoreRole.Find(ctx, in)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, out); errDeal != nil {
		return nil, errDeal
	}
	return out, err
}

// List 分页读取
func (s *sStoreRole) List(ctx context.Context, in *do.StoreRoleListInput) (out *do.StoreRoleListOutput, err error) {
	out, err = dao.StoreRole.List(ctx, in)
	if err != nil {
		return nil, err
	}
	if errDeal := s.deal(ctx, out.Items); errDeal != nil {
		return nil, errDeal
	}
	return out, err
}

// Add 新增
func (s *sStoreRole) Add(ctx context.Context, in *do.StoreRole) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreRole.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreRole) Edit(ctx context.Context, in *do.StoreRole) (affected int64, err error) {
	_, err = dao.StoreRole.Edit(ctx, in.RoleId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreRole) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.StoreRole.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// EncodeAuthPerm 编译权限
func (s *sStoreRole) EncodeAuthPerm(in []model.AuthPerm) string {
	out := make([]string, 0, len(in))
	for i := range in {
		for _, act := range in[i].Act {
			out = append(out, fmt.Sprintf("res:%s:%s", in[i].Res, act))
		}
	}
	return gconv.String(out)
}

// Init 更新初始化角色，当内置角色的订阅改变时，更新数据库
func (s *sStoreRole) Init(ctx context.Context) error {
	query := &do.StoreRoleListInput{Where: do.StoreRole{Buildin: true}}
	query.Page = 1
	query.Size = 100
	total := 1

	for query.Page <= total {
		roles, errFind := s.List(ctx, query)
		if errFind != nil {
			return errFind
		}
		if len(roles.Items) == 0 {
			return nil
		}
		total = roles.Total
		query.Page++
		// 分页更新
		storeIds := make([]uint, len(roles.Items))
		roleMp := make(map[uint][]*entity.StoreRole, len(roles.Items))
		for i := range roles.Items {
			storeIds[i] = roles.Items[i].StoreId
			if _, ok := roleMp[roles.Items[i].StoreId]; !ok {
				roleMp[roles.Items[i].StoreId] = make([]*entity.StoreRole, 0, 10)
			}
			roleMp[roles.Items[i].StoreId] = append(roleMp[roles.Items[i].StoreId], roles.Items[i])
		}

		mp, errStoreBase := service.StoreBase().Find(ctx, &model.StoreBaseListInput{Where: do.StoreBase{StoreId: array.ArrayUnique(storeIds)}})
		if errStoreBase != nil {
			return errStoreBase
		}

		roleCfg := s.getRoleCfgMp(ctx, 0)

		typeMp := make(map[uint]map[string][]uint, 10)
		for _, store := range mp {
			if _, ok := typeMp[store.StoreType]; !ok {
				typeMp[store.StoreType] = make(map[string][]uint, 10)
			}
			if _, ok := roleMp[store.StoreId]; !ok {
				continue
			}
			for _, role := range roleMp[store.StoreId] {
				for _, v := range roleCfg[model.StoreTypeEnum(store.StoreType)] {
					if v.RoleKey != role.RoleKey || v.Resource == role.Resource {
						continue
					}

					if _, ok := typeMp[store.StoreType][role.RoleKey]; !ok {
						typeMp[store.StoreType][role.RoleKey] = make([]uint, 0, 10)
					}
					typeMp[store.StoreType][role.RoleKey] = append(typeMp[store.StoreType][role.RoleKey], store.StoreId)
				}
			}
		}

		for storeType, roleKeyMp := range typeMp {
			for roleKey, storeIds2 := range roleKeyMp {
				for _, role := range roleCfg[model.StoreTypeEnum(storeType)] {
					if role.RoleKey != roleKey {
						continue
					}
					_, err := dao.StoreRole.EditWhere(ctx,
						&do.StoreRoleListInput{
							Where: do.StoreRole{Buildin: true, StoreId: array.ArrayUnique(storeIds2), RoleKey: roleKey},
						},
						&do.StoreRole{Resource: role.Resource},
					)
					if err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

// getBuyerRoleCfg 获取采购角色配置
func (s *sStoreRole) getBuyerRoleCfg(ctx context.Context, storeId any) []*do.StoreRole {
	buyer := []*do.StoreRole{
		{RoleName: "店长", RoleKey: prms.RoleKeyAdmin, StoreId: storeId, Resource: s.EncodeAuthPerm(prms.BuyerManager), Buildin: true, RoleSort: 10},
		{RoleName: "采购经理", RoleKey: prms.RoleKeyPurchase, StoreId: storeId, Resource: s.EncodeAuthPerm(prms.BuyerPurchase), Buildin: true, RoleSort: 20},
		{RoleName: "财务人员", RoleKey: prms.RoleKeyFinance, StoreId: storeId, Resource: s.EncodeAuthPerm(prms.BuyerFinance), Buildin: true, RoleSort: 30},
		{RoleName: "厨师长", RoleKey: prms.RoleKeyCook, StoreId: storeId, Resource: s.EncodeAuthPerm(prms.BuyerCook), Buildin: true, RoleSort: 40},
		{RoleName: "店员", RoleKey: prms.RoleKeyClerk, StoreId: storeId, Resource: s.EncodeAuthPerm(prms.BuyerClerk), Buildin: true, RoleSort: 50},
	}
	return buyer
}

// getSellerRoleCfg 获取销售角色配置
func (s *sStoreRole) getSellerRoleCfg(ctx context.Context, storeId any) []*do.StoreRole {
	seller := []*do.StoreRole{
		{RoleName: "高级管理员", RoleKey: prms.RoleKeyAdmin, StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerManager), Buildin: true, RoleSort: 10},
		{RoleName: "商品管理员", RoleKey: "Product", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerProduct), Buildin: true, RoleSort: 20},
		{RoleName: "打单管理员", RoleKey: "Order", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerOrder), Buildin: true, RoleSort: 30},
		{RoleName: "财务", RoleKey: "Finance", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerFinance), Buildin: true, RoleSort: 40},
		{RoleName: "销售", RoleKey: "Sale", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerSale), Buildin: true, RoleSort: 50},
		{RoleName: "售前", RoleKey: "PreSale", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerPreSale), Buildin: true, RoleSort: 60},
		{RoleName: "客服", RoleKey: "CustomerSrv", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.SellerCustomerSrv), Buildin: true, RoleSort: 70},
	}
	return seller
}

// getYlRoleCfg 获取销售角色配置
func (s *sStoreRole) getYlRoleCfg(ctx context.Context, storeId any) []*do.StoreRole {
	seller := []*do.StoreRole{
		{RoleName: "超级管理员", RoleKey: "YlSuper", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlSuper), Buildin: true, RoleSort: 10},
		{RoleName: "高级管理员", RoleKey: "YlAdmin", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlAdmin), Buildin: true, RoleSort: 20},
		{RoleName: "供应商管理员", RoleKey: "YlSellerManager", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlSellerManager), Buildin: true, RoleSort: 30},
		{RoleName: "采购商管理员", RoleKey: "YlBuyerManager", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlBuyerManager), Buildin: true, RoleSort: 40},
		{RoleName: "打单管理员", RoleKey: "YlOrder", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlOrder), Buildin: true, RoleSort: 50},
		{RoleName: "商品管理员", RoleKey: "YlProduct", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlProduct), Buildin: true, RoleSort: 60},
		{RoleName: "销售", RoleKey: "YlSale", StoreId: storeId, Resource: s.EncodeAuthPerm(prms.YlSale), Buildin: true, RoleSort: 70},
	}
	return seller
}
func (s *sStoreRole) getRoleCfgMp(ctx context.Context, storeId any) map[model.StoreTypeEnum][]*do.StoreRole {
	return map[model.StoreTypeEnum][]*do.StoreRole{
		consts.StoreTypeBuyer:      s.getBuyerRoleCfg(ctx, storeId),
		consts.StoreTypeBuyerGroup: s.getBuyerRoleCfg(ctx, storeId),
		consts.StoreTypeSeller:     s.getSellerRoleCfg(ctx, storeId),
		consts.StoreTypeYL:         s.getYlRoleCfg(ctx, storeId),
	}
}

// InitRoles 初始化角色
func (s *sStoreRole) InitRoles(ctx context.Context, storeId any, storeType model.StoreTypeEnum) error {
	buyer := s.getBuyerRoleCfg(ctx, storeId)
	buyerGroup := buyer
	seller := s.getSellerRoleCfg(ctx, storeId)

	var err error
	switch storeType {
	case consts.StoreTypeBuyer:
		_, err = dao.StoreRole.Saves(ctx, buyer)
	case consts.StoreTypeBuyerGroup:
		_, err = dao.StoreRole.Saves(ctx, buyerGroup)
	case consts.StoreTypeSeller:
		_, err = dao.StoreRole.Saves(ctx, seller)
	}
	return err
}

// GetMyList 店铺管理，获取我管理的角色
func (s *sStoreRole) GetMyList(ctx context.Context, in *model.StoreVoInput) (out *do.StoreRoleListOutput, err error) {
	query := &do.StoreRoleListInput{
		BaseList: in.BaseList,
	}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.StoreRole.Columns().StoreId, Val: service.BizCtx().GetStoreId(ctx), Symbol: ml.EQ,
	})
	if !g.IsEmpty(in.Search) {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: dao.StoreRole.Columns().RoleName, Val: "%" + in.Search + "%", Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreRole.Columns().CreatedAt, Val: in.StartTime, Symbol: ml.GE,
		})
	}

	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreRole.Columns().CreatedAt, Val: in.EndTime, Symbol: ml.LT,
		})
	}
	out, err = dao.StoreRole.List(ctx, query)
	return out, err
}

// GetRoleMp 获取角色权限
func (s *sStoreRole) GetRoleMp(ctx context.Context, userIds []int64, storeId uint) (map[int64][]*entity.StoreRole, error) {
	type tmp struct {
		UserId int64 `json:"user_id"`
		entity.StoreRole
	}
	res := make([]*tmp, 0)
	err := dao.UserRoleCompany.Ctx(ctx).As("ur").
		InnerJoin(dao.StoreRole.Table(), "sr", "sr.role_id = ur.role_id").
		WhereIn("ur."+dao.UserRoleCompany.Columns().UserId, userIds).
		Where("ur."+dao.UserRoleCompany.Columns().StoreId, storeId).Fields("sr.*,ur.user_id").Scan(&res)

	if err != nil {
		return nil, err
	}
	out := make(map[int64][]*entity.StoreRole, len(res))
	if len(res) == 0 {
		return nil, nil
	}
	for _, v := range res {
		if _, ok := out[v.UserId]; !ok {
			out[v.UserId] = make([]*entity.StoreRole, 0)
		}
		out[v.UserId] = append(out[v.UserId], &v.StoreRole)

	}

	return out, nil
}

type Permission struct {
	mp map[model.AuthResEnum][]model.AuthActEnum
	in []string
}

func NewPermission(in []string) *Permission {
	return &Permission{in: in, mp: nil}
}

func (t *Permission) decode() *Permission {
	mp := make(map[model.AuthResEnum][]model.AuthActEnum)
	for i := range t.in {
		a := strings.Split(t.in[i], ":")
		res := model.AuthResEnum(a[1])
		if _, ok := mp[res]; !ok {
			mp[res] = []model.AuthActEnum{model.AuthActEnum(a[2])}
		} else {
			mp[res] = append(mp[res], model.AuthActEnum(a[2]))
		}
	}
	return t
}

func (t *Permission) Check(in model.AuthResEnum, act model.AuthActEnum) bool {
	if t.mp == nil {
		t.decode()
	}
	if _, ok := t.mp[in]; !ok {
		return false
	}
	for i := range t.mp[in] {
		if t.mp[in][i] == act {
			return true
		}
	}
	return true
}
