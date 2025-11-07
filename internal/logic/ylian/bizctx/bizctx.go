package bizctx

import (
	"context"
	"encoding/json"
	"fmt"
	"yinglianai.com/internal/consts/prms"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type (
	sBizCtx struct{}
)

func init() {
	service.RegisterBizCtx(New())
}

func New() *sBizCtx {
	return &sBizCtx{}
}

// Init initializes and injects custom business context object into request context.
func (s *sBizCtx) Init(r *ghttp.Request, customCtx *model.Context) {
	r.SetCtxVar(consts.ContextKey, customCtx)
}

// Get retrieves and returns the user object from context.
// It returns nil if nothing found in given context.
func (s *sBizCtx) Get(ctx context.Context) *model.Context {
	value := ctx.Value(consts.ContextKey)
	if value == nil {
		return nil
	}
	if localCtx, ok := value.(*model.Context); ok {
		return localCtx
	}
	return nil
}

// SetUser injects business user object into context.
func (s *sBizCtx) SetUser(ctx context.Context, ctxUser *model.ContextUser) {
	//if ctxUser.ClientId == 1 {
	//	//user admin
	//	userAdmin, _ := dao.UserAdmin.Get(ctx, ctxUser.UserId)
	//
	//	if !g.IsEmpty(userAdmin) {
	//		//角色编号:0-用户;2-商家;3-门店;9-平台;
	//		ctxUser.RoleId = consts.RolePlatformAdmin
	//
	//		userRole, _ := dao.UserRole.Get(ctx, userAdmin.UserRoleId)
	//
	//		if !g.IsEmpty(userRole) {
	//			ctxUser.Roles = make([]*entity.UserRole, 0, 1)
	//			ctxUser.Roles = append(ctxUser.Roles, userRole)
	//
	//			entitys, _ := dao.MenuBase.Gets(ctx, gstr.Split(userRole.MenuIds, ","))
	//			ctxUser.Authorities = entitys
	//		}
	//	}
	//}
	//user admin
	if len(ctxUser.RoleId) != 0 {
		role, errStoreRole := service.StoreRole().Gets(ctx, ctxUser.RoleId)
		if errStoreRole != nil {
			g.Log().Error(ctx, errStoreRole)
		}
		if !g.IsEmpty(role) {
			ctxUser.Roles = role
		} else {
			ctxUser.Roles = nil
		}
	}
	s.Get(ctx).User = ctxUser
}

// updateCtxUser 更新信息
func (s *sBizCtx) updateCtxUser(ctx context.Context) {
	ctxUser := s.Get(ctx).User
	if ctxUser == nil {
		return
	}

	// 查询该账号所有的绑定
	userRoleCompany, errUserRoleCompany := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{UserId: ctxUser.UserId},
	})
	if errUserRoleCompany != nil {
		g.Log().Error(ctx, "查询用户角色失败", errUserRoleCompany, userRoleCompany)
		panic(gerror.NewCode(code.LoginFail))
	}

	ctxUser.UserRoleMp = make(map[uint][]*entity.UserRoleCompany, 10)
	storeIds := make([]uint, 0)
	if len(userRoleCompany) > 0 {
		for _, v := range userRoleCompany {
			storeIds = append(storeIds, v.StoreId)
			ctxUser.UserRoleMp[v.StoreId] = append(ctxUser.UserRoleMp[v.StoreId], v)
		}
	}

	// 绑定的所有店铺
	ctxUser.StoreMp = make(map[uint]*entity.StoreBase, len(storeIds))
	if len(storeIds) > 0 {
		storeList, errStoreBase := service.StoreBase().Gets(ctx, storeIds)
		if errStoreBase != nil {
			g.Log().Error(ctx, "查询店铺失败", errStoreBase, storeList)
			panic(gerror.NewCode(code.LoginFail))
		}

		if len(storeList) > 0 {
			for i := range storeList {
				ctxUser.StoreMp[storeList[i].StoreId] = storeList[i]
			}
		}
	}
	s.Get(ctx).User = ctxUser
}

// SwitchStore 切换店铺
func (s *sBizCtx) SwitchStore(ctx context.Context) {
	ctxUser := s.Get(ctx).User
	if ctxUser == nil {
		return
	}
	if model.UserTypeEnum(ctxUser.UserType) == consts.UserTypeAdmin {
		return
	}
	req := g.RequestFromCtx(ctx)
	// 多店铺，切换店铺
	// 不传，使用默认店铺
	yStoreIdStr := req.Header.Get(consts.HttpYStoreId)
	yStoreId := gconv.Uint(yStoreIdStr)
	if yStoreId == 0 {
		// 未入驻，判断是否入驻
		// 入驻后，获取默认店铺
		if ctxUser.StoreId == 0 {
			defaultStore, errStore := service.StoreBase().GetDefaultStore(ctx, ctxUser.UserId)
			if errStore != nil {
				g.Log().Errorf(ctx, "获取默认角色失败： %s %+v", errStore, defaultStore)
				panic(gerror.NewCode(code.LoginFail))
			}
			if defaultStore != nil {
				yStoreId = defaultStore.StoreId
			}
		}
	}
	if yStoreId == 0 {
		return
	}
	s.updateCtxUser(ctx)
	ctxUser = s.Get(ctx).User

	if v, ok := ctxUser.StoreMp[yStoreId]; ok {
		ctxUser.StoreId = yStoreId
		ctxUser.StoreType = model.StoreTypeEnum(v.StoreType)
	}

	if v, ok := ctxUser.UserRoleMp[ctxUser.StoreId]; ok {
		roleIds := make([]int64, 0)
		for k := range v {
			roleIds = append(roleIds, v[k].RoleId)
		}
		ctxUser.RoleId = roleIds
	}

	g.Log().Debugf(ctx, "ctxUser.RoleId: %d", ctxUser.RoleId)

	role, errStoreRole := service.StoreRole().Gets(ctx, ctxUser.RoleId)
	if errStoreRole != nil {
		g.Log().Error(ctx, "查询角色信息失败", errStoreRole, role)
		panic(gerror.NewCode(code.LoginFail))
	}
	if !g.IsEmpty(role) {
		ctxUser.Roles = role
	} else {
		ctxUser.Roles = nil
	}

	s.Get(ctx).User = ctxUser
}

func (s *sBizCtx) GetUser(ctx context.Context) *model.ContextUser {
	if v := s.Get(ctx); v != nil && v.User != nil {
		return v.User
	}
	return nil
}

func (s *sBizCtx) GetUserId(ctx context.Context) uint {
	if v := s.Get(ctx); v != nil && v.User != nil {
		return v.User.UserId
	}

	return 0
}

func (s *sBizCtx) GetStoreId(ctx context.Context) uint {
	if v := s.Get(ctx); v != nil && v.User != nil {
		return v.User.StoreId
	}

	return 0
}

func (s *sBizCtx) GetStoreGroupId(ctx context.Context) int64 {
	if v := s.Get(ctx); v != nil && v.User != nil {
		return v.User.StoreGroupId
	}

	return 0
}

func (s *sBizCtx) GetStoreTpe(ctx context.Context) model.StoreTypeEnum {
	if v := s.Get(ctx); v != nil && v.User != nil {
		return v.User.StoreType
	}

	return 0
}

func (s *sBizCtx) GetPermissions(ctx context.Context) []string {
	if v := s.Get(ctx); v != nil && v.User != nil {
		if v.User.Roles != nil {
			perm := make([]string, 0, 100)
			permMp := make(map[string]struct{}, 100)
			for i := range v.User.Roles {
				for _, p := range v.User.Roles[i].Permissions {
					permMp[p] = struct{}{}
				}
			}
			for p := range permMp {
				perm = append(perm, p)
			}
			return perm
		}
		if v.User.StoreId == 0 && model.UserTypeEnum(v.User.UserType) != consts.UserTypeAdmin {
			// 未入驻账号，默认权限
			cfg := make([]model.AuthPerm, 0)
			if model.UserTypeEnum(v.User.UserType) == consts.UserTypeSeller {
				cfg = []model.AuthPerm{
					{prms.AuthSellerMy, []model.AuthActEnum{prms.R, prms.C, prms.U, prms.D}},
					{prms.AuthSellerStoreEntry, []model.AuthActEnum{prms.R, prms.C}},
				}
			} else {
				cfg = []model.AuthPerm{
					{prms.AuthBuyerMy, []model.AuthActEnum{prms.R, prms.C, prms.U, prms.D}},
				}
			}
			perm := make([]string, 0)
			resource := service.StoreRole().EncodeAuthPerm(cfg)
			_ = json.Unmarshal([]byte(resource), &perm)
			return perm
		}
	}

	return nil
}

// HasAllResource 是否有所有资源权限
func (s *sBizCtx) HasAllResource(ctx context.Context) bool {
	if v := s.Get(ctx); v != nil && v.User != nil {
		if v.User.Roles != nil {
			allResource := fmt.Sprintf("res:%s:%s", prms.AuthSellerResource, prms.ALL)
			for i := range v.User.Roles {
				for _, p := range v.User.Roles[i].Permissions {
					if p == allResource {
						return true
					}
				}
			}
		}
	}
	return false
}
