package store

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sYlEmployee struct{}

func init() {
	service.RegisterYlStoreEmployee(NewYlEmployee())
}

func NewYlEmployee() *sYlEmployee {
	return &sYlEmployee{}
}

// BindCompanyEmployee 新增员工
func (s *sYlEmployee) BindCompanyEmployee(ctx context.Context, in []*model.EmployeeBind) error {
	roles := make([]*do.UserRoleCompany, 0)
	roleMp := make(map[uint]map[string]int64, len(in))
	roleAddMp := make(map[uint]map[string]bool, len(in))

	for _, bind := range in {
		if _, ok := roleMp[bind.UserId]; !ok {
			roleMp[bind.UserId] = make(map[string]int64, 10)

			// 查找指定类型的角色绑定
			query := &do.UserRoleCompanyListInput{}
			query.WhereExt = append(query.WhereExt, &ml.WhereExt{
				Column: "ur." + dao.UserRoleCompany.Columns().UserId, Val: bind.UserId, Symbol: ml.EQ,
			})
			query.WhereExt = append(query.WhereExt, &ml.WhereExt{
				Column: "sb." + dao.StoreBase.Columns().StoreType,
				Val:    []model.StoreTypeEnum{consts.StoreTypeYL},
				Symbol: ml.IN,
			})

			roleList, errStoreRole := dao.UserRoleCompany.FindEmployeeBindRole(ctx, query)
			if errStoreRole != nil {
				return errStoreRole
			}
			for x := range roleList {
				key := fmt.Sprintf("%d:%d", roleList[x].StoreId, roleList[x].RoleId)
				roleMp[bind.UserId][key] = roleList[x].Id
			}
		}
		if _, ok := roleAddMp[bind.UserId]; !ok {
			roleAddMp[bind.UserId] = make(map[string]bool, 10)
		}

		if !g.IsEmpty(bind.BindRoleKey) {
			storeRoles, errStoreRole := service.StoreRole().GetByKeys(ctx, bind.BindStoreId, bind.BindRoleKey)
			if errStoreRole != nil {
				return errStoreRole
			}
			for m := range storeRoles {
				key := fmt.Sprintf("%d:%d", storeRoles[m].StoreId, storeRoles[m].RoleId)
				roleAddMp[bind.UserId][key] = true

				if _, ok := roleMp[bind.UserId][key]; ok {
					continue
				}
				// 添加员工
				r := &do.UserRoleCompany{
					StoreId:      bind.BindStoreId,
					UserId:       bind.UserId,
					RoleId:       storeRoles[m].RoleId,
					StoreGroupId: 0,
				}
				roles = append(roles, r)
			}
		}
	}
	delIds := make([]int64, 0)
	for userId := range roleMp {
		for key := range roleMp[userId] {
			if _, ok := roleAddMp[userId][key]; ok {
				continue
			}
			delIds = append(delIds, roleMp[userId][key])
		}
	}
	if len(delIds) > 0 {
		if _, errRemove := service.UserRoleCompany().Remove(ctx, delIds); errRemove != nil {
			return errRemove
		}
	}
	if len(roles) > 0 {
		if _, errAdd := service.UserRoleCompany().BatchAdd(ctx, roles); errAdd != nil {
			return errAdd
		}
	}
	return nil
}

// DoAddEmployee 新增员工
func (s *sYlEmployee) DoAddEmployee(ctx context.Context, in *model.EmployeeAddInput) error {
	if g.IsEmpty(in.UserId) {
		if g.IsEmpty(in.Phone) || g.IsEmpty(in.UserName) {
			return gerror.New("请输入手机号或用户名")
		}
		// 检查用户是否被注册
		dbUserBase, errUserBase := service.UserBase().GetByAccount(ctx, in.Phone, in.UserType)

		if errUserBase != nil {
			return errUserBase
		}
		if dbUserBase != nil {
			return gerror.New("该用户已经被添加为员工，不能重复添加")
		}
		// 添加用户
		userId, errDoRegister := service.Register().DoRegister(ctx, &model.RegisterInput{
			Phone:       in.Phone,
			Sms:         "",
			CountryCode: in.CountryCode,
			Password:    "",
			UserType:    in.UserType,
		})
		if errDoRegister != nil {
			return errDoRegister
		}

		in.UserId = userId
		_, errEditUserInfo := service.UserInfo().Edit(ctx, &do.UserInfo{
			UserId:       in.UserId,
			UserNickname: in.UserName,
		})
		if errEditUserInfo != nil {
			return errEditUserInfo
		}
	}

	// 添加员工
	e := &do.StoreEmployee{
		StoreId:      in.StoreId,
		StoreGroupId: in.StoreGroupId,
		UserId:       in.UserId,
		EmployeeNo:   in.EmployeeNo,
	}
	_, errStoreEmployee := dao.StoreEmployee.Add(ctx, e)
	if errStoreEmployee != nil {
		return errStoreEmployee
	}

	// 绑定集团角色
	if in.BindCompany == nil {
		in.BindCompany = make([]*model.EmployeeBind, 0)
	}
	for i := range in.BindCompany {
		if g.IsEmpty(in.BindCompany[i].UserId) {
			in.BindCompany[i].UserId = in.UserId
		}
	}
	errBindEmployee := s.BindCompanyEmployee(ctx, in.BindCompany)
	if errBindEmployee != nil {
		return errBindEmployee
	}

	return nil
}

// AddEmployee 新增员工
func (s *sYlEmployee) AddEmployee(ctx context.Context, in *model.EmployeeAddInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if g.IsEmpty(in.BindSelfRoleKey) {
			return gerror.New("请选择店铺和角色")
		}
		in.BindCompany = []*model.EmployeeBind{
			{
				BindRoleKey: in.BindSelfRoleKey,
				BindStoreId: in.StoreId,
			},
		}

		err := s.DoAddEmployee(ctx, in)
		if err != nil {
			return err
		}
		return nil
	})
	return errTx
}
func (s *sYlEmployee) EditEmployee(ctx context.Context, in *model.EmployeeEditInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if g.IsEmpty(in.BindSelfRoleKey) {
			return gerror.New("请选择角色")
		}

		old, err := s.doEitEmployee(ctx, in)
		if err != nil {
			return err
		}

		in.BindCompany = []*model.EmployeeBind{
			{
				UserId:      uint(old.UserId),
				BindRoleKey: in.BindSelfRoleKey,
				BindStoreId: old.StoreId,
			},
		}
		errBindEmployee := s.BindCompanyEmployee(ctx, in.BindCompany)
		if errBindEmployee != nil {
			return errBindEmployee
		}
		return nil
	})
	return errTx
}
func (s *sYlEmployee) doEitEmployee(ctx context.Context, in *model.EmployeeEditInput) (*entity.StoreEmployee, error) {
	old, errFind := dao.StoreEmployee.FindOne(ctx, &do.StoreEmployeeListInput{
		Where: do.StoreEmployee{
			EmployeeId: in.EmployeeId,
		},
	})
	if errFind != nil || old == nil {
		g.Log().Error(ctx, "StoreEmployee FindOne err: ", errFind, old)
		return nil, gerror.New("员工不存在")
	}
	if old.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
	}
	// 编辑员工
	_, errStoreEmployee := dao.StoreEmployee.EditWhere(ctx,
		&do.StoreEmployeeListInput{Where: do.StoreEmployee{EmployeeId: old.EmployeeId}},
		&do.StoreEmployee{EmployeeNo: in.EmployeeNo},
	)
	if errStoreEmployee != nil {
		return nil, errStoreEmployee
	}
	// 编辑用户名
	_, errEditUserInfo := service.UserInfo().Edit(ctx, &do.UserInfo{
		UserId:       old.UserId,
		UserNickname: in.UserName,
	})
	if errEditUserInfo != nil {
		return nil, errEditUserInfo
	}
	return old, nil
}

// RemoveEmployee 删除
func (s *sYlEmployee) RemoveEmployee(ctx context.Context, id any) (affected int64, err error) {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		old, errFind := dao.StoreEmployee.Find(ctx, &do.StoreEmployeeListInput{
			Where: do.StoreEmployee{
				EmployeeId: id,
			},
		})
		if errFind != nil {
			return errFind
		}
		if old == nil {
			return gerror.New("员工不存在")
		}
		userIds := make([]interface{}, 0, 10)
		for _, v := range old {
			if v.StoreId != service.BizCtx().GetStoreId(ctx) {
				return gerror.NewCode(code.AuthNoDataWPerm)
			}
			if uint(v.UserId) == service.BizCtx().GetUserId(ctx) {
				return gerror.New("不能删除自己")
			}
			userIds = append(userIds, v.UserId)
		}

		affected, err = dao.UserRoleCompany.RemoveWhere(ctx, &do.UserRoleCompanyListInput{
			Where: do.UserRoleCompany{UserId: userIds},
		})
		if err != nil {
			return err
		}

		affected, err = dao.StoreEmployee.Remove(ctx, id)
		if err != nil {
			return err
		}

		return service.User().SoftRemove(ctx, userIds)
	})
	return affected, errTx
}
