package store

import (
	"context"
	"fmt"
	"math"
	"yinglianai.com/internal/consts/prms"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sStoreEmployee struct{}

func init() {
	service.RegisterStoreEmployee(NewStoreEmployee())
}

func NewStoreEmployee() *sStoreEmployee {
	return &sStoreEmployee{}
}

// Get 查询一条记录
func (s *sStoreEmployee) Get(ctx context.Context, id any) (out *entity.StoreEmployee, err error) {
	var entities []*entity.StoreEmployee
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
func (s *sStoreEmployee) Gets(ctx context.Context, id any) (list []*entity.StoreEmployee, err error) {
	list, err = dao.StoreEmployee.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// Find 查询数据
func (s *sStoreEmployee) Find(ctx context.Context, in *do.StoreEmployeeListInput) (out []*entity.StoreEmployee, err error) {
	out, err = dao.StoreEmployee.Find(ctx, in)
	if err != nil {
		return nil, err
	}
	return out, err
}

func (s *sStoreEmployee) GetMyEmployee(ctx context.Context, id any) (out *model.EmployeeDetailVo, err error) {
	out = &model.EmployeeDetailVo{}
	storeEmployee, errStoreEmployee := service.StoreEmployee().Get(ctx, id)
	if errStoreEmployee != nil {
		return nil, errStoreEmployee
	}

	userInfo, errUserInfo := service.UserInfo().Get(ctx, storeEmployee.UserId)
	if errUserInfo != nil {
		return nil, errUserInfo
	}

	out.StoreEmployee = *storeEmployee
	out.User = userInfo

	query := &do.UserRoleCompanyListInput{}

	query.WhereExt = append(query.WhereExt, &ml.WhereExt{
		Column: "ur." + dao.UserRoleCompany.Columns().UserId, Val: storeEmployee.UserId, Symbol: ml.EQ,
	})

	companyStoreIds := service.StoreCompany().GetIdsBelongToStore(ctx, storeEmployee.StoreId, 0)
	query.WhereExt = append(query.WhereExt, &ml.WhereExt{
		Column: "ur." + dao.UserRoleCompany.Columns().StoreId, Val: companyStoreIds, Symbol: ml.IN,
	})

	storeOfEmployee, errStoreBase := service.StoreBase().Get(ctx, storeEmployee.StoreId)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	if model.StoreTypeEnum(storeOfEmployee.StoreType) == consts.StoreTypeBuyer ||
		model.StoreTypeEnum(storeOfEmployee.StoreType) == consts.StoreTypeSeller {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    storeOfEmployee.StoreType,
			Symbol: ml.EQ,
		})
	} else if model.StoreTypeEnum(storeOfEmployee.StoreType) == consts.StoreTypeBuyerGroup {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    consts.StoreTypeBuyer,
			Symbol: ml.EQ,
		})
	}

	roles, errUserRoleCompany := dao.UserRoleCompany.FindEmployeeBindRole(ctx, query)
	if errUserRoleCompany != nil {
		return nil, errUserRoleCompany
	}

	roleIds := make([]int64, 0, len(roles))
	StoreIds := make([]uint, 0, len(roles))

	for i := range roles {
		roleIds = append(roleIds, roles[i].RoleId)
		StoreIds = append(StoreIds, roles[i].StoreId)
	}
	out.BindRole = make([]*entity.StoreRole, 0)
	out.BindStore = make([]*entity.StoreBase, 0)

	if len(roleIds) > 0 {
		roleList, errRoleList := service.StoreRole().Find(ctx, &do.StoreRoleListInput{
			Where: do.StoreRole{
				RoleId: array.ArrayUnique(roleIds),
			},
		})
		if errRoleList != nil {
			return nil, errRoleList
		}
		for i := range roleList {
			roleList[i].Permissions = nil
			roleList[i].Resource = ""
		}
		out.BindRole = roleList
	}

	if len(StoreIds) > 0 {
		storeList, errStoreList := service.StoreBase().Find(ctx, &model.StoreBaseListInput{
			Where: do.StoreBase{
				StoreId: StoreIds,
			},
		})
		if errStoreList != nil {
			return nil, errStoreList
		}
		out.BindStore = storeList
	}
	return out, nil
}
func (s *sStoreEmployee) buildMyEmployeeListQuery(ctx context.Context, in *model.MyEmployeeListInput) *do.StoreEmployeeListInput {
	query := &do.StoreEmployeeListInput{
		BaseList: in.BaseList,
	}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "se." + dao.StoreEmployee.Columns().StoreId, Val: in.StoreId, Symbol: ml.EQ,
	})
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "se." + dao.StoreEmployee.Columns().CreatedAt, Val: in.StartTime, Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "se." + dao.StoreEmployee.Columns().CreatedAt, Val: in.EndTime, Symbol: ml.LT,
		})
	}
	if in.Search != "" {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("se."+dao.StoreEmployee.Columns().EmployeeNo, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("ui."+dao.UserInfo.Columns().UserAccount, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("ui."+dao.UserInfo.Columns().UserNickname, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("ui."+dao.UserInfo.Columns().UserMobile, "%"+in.Search+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	return query
}

func (s *sStoreEmployee) getMyEmployeeList(ctx context.Context, in *do.StoreEmployeeListInput, p *model.MyEmployeeListInput) (out *do.StoreEmployeeListOutput, err error) {

	query := dao.StoreEmployee.Ctx(ctx).As("se").Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)
	if !g.IsEmpty(p.Search) {
		query = query.InnerJoin(dao.UserInfo.Table(), "ui", "se.user_id = ui.user_id")
	}
	out = &do.StoreEmployeeListOutput{
		Items: make([]*entity.StoreEmployee, 0),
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
	query = query.Fields("se.*").Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
func (s *sStoreEmployee) GetMyEmployeeList(ctx context.Context, in *model.MyEmployeeListInput) (out *model.MyEmployeeListOutput, err error) {
	query := s.buildMyEmployeeListQuery(ctx, in)
	list, errList := s.getMyEmployeeList(ctx, query, in)
	if errList != nil {
		return nil, errList
	}
	out = &model.MyEmployeeListOutput{
		Items:   make([]*model.EmployeeVo, 0),
		Page:    list.Page,
		Total:   list.Total,
		Records: list.Records,
		Size:    list.Size,
	}
	if len(list.Items) == 0 {
		return out, nil
	}

	userIds := make([]int64, 0, len(list.Items))
	for i := range list.Items {
		userIds = append(userIds, list.Items[i].UserId)
	}
	userInfos, errUserInfo := service.UserInfo().Gets(ctx, userIds)
	if errUserInfo != nil {
		return nil, errUserInfo
	}

	roleMp, errGetRoleMp := service.StoreRole().GetRoleMp(ctx, userIds, in.StoreId)
	if errGetRoleMp != nil {
		return nil, errGetRoleMp
	}

	q := &do.UserRoleCompanyListInput{}

	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: "ur." + dao.UserRoleCompany.Columns().UserId, Val: userIds, Symbol: ml.IN,
	})

	// 统计员工绑定的角色和店铺
	storeOfEmployee, errStoreBase := service.StoreBase().Get(ctx, in.StoreId)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	if model.StoreTypeEnum(storeOfEmployee.StoreType) == consts.StoreTypeBuyer ||
		model.StoreTypeEnum(storeOfEmployee.StoreType) == consts.StoreTypeSeller {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    storeOfEmployee.StoreType,
			Symbol: ml.EQ,
		})
	} else if model.StoreTypeEnum(storeOfEmployee.StoreType) == consts.StoreTypeBuyerGroup {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreType,
			Val:    consts.StoreTypeBuyer,
			Symbol: ml.EQ,
		})
	}

	stat, errUserRoleCompany := dao.UserRoleCompany.StatEmployeeBindStore(ctx, q)
	if errUserRoleCompany != nil {
		return nil, errUserRoleCompany
	}

	for i := range list.Items {
		vo := &model.EmployeeVo{
			StoreEmployee: *list.Items[i],
			Roles:         make([]*entity.StoreRole, 0),
		}
		if len(userInfos) > 0 {
			for j := range userInfos {
				if int64(userInfos[j].UserId) == vo.UserId {
					vo.User = userInfos[j]
					break
				}
			}
		}
		if len(stat) > 0 {
			for j := range stat {
				if stat[j].UserId == vo.UserId {
					vo.Bind = *stat[j]
					break
				}
			}
		}
		if _, ok := roleMp[vo.UserId]; ok {
			vo.Roles = roleMp[vo.UserId]
		}
		out.Items = append(out.Items, vo)
	}

	return out, nil
}

// Save 新增
func (s *sStoreEmployee) Save(ctx context.Context, in *do.StoreEmployee) (lastInsertId int64, err error) {
	old, errFind := dao.StoreEmployee.FindOne(ctx, &do.StoreEmployeeListInput{
		Where: do.StoreEmployee{
			StoreId: in.StoreId,
			UserId:  in.UserId,
		},
	})
	if errFind != nil {
		return 0, errFind
	}
	if old != nil {
		in.EmployeeId = old.EmployeeId
		in.StoreGroupId = old.StoreGroupId

		_, err = dao.StoreEmployee.Save(ctx, in)
		if err != nil {
			return 0, err
		}
		return old.EmployeeId, nil
	} else {
		lastInsertId, err = dao.StoreEmployee.Add(ctx, in)
		if err != nil {
			return 0, err
		}
		return lastInsertId, nil
	}
}

// BindStoreEmployee 新增员工
func (s *sStoreEmployee) BindStoreEmployee(ctx context.Context, in []*model.EmployeeBind) error {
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
				Val:    []model.StoreTypeEnum{consts.StoreTypeBuyer},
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

// BindCompanyEmployee 新增员工
func (s *sStoreEmployee) BindCompanyEmployee(ctx context.Context, in []*model.EmployeeBind) error {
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
				Val:    []model.StoreTypeEnum{consts.StoreTypeBuyerGroup, consts.StoreTypeSeller, consts.StoreTypeYL},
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
func (s *sStoreEmployee) DoAddEmployee(ctx context.Context, in *model.EmployeeAddInput) error {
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
			// 检查用户是否
			StoreEmployee, errStoreEmployee := service.StoreEmployee().Find(ctx, &do.StoreEmployeeListInput{
				Where: do.StoreEmployee{
					UserId: dbUserBase.UserId,
				},
			})
			if errStoreEmployee != nil {
				return errStoreEmployee
			}
			if StoreEmployee != nil {
				return gerror.New("该用户已经被添加为员工，不能重复添加")
			}
			in.UserId = dbUserBase.UserId
		} else {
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
		}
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
	_, errStoreEmployee := s.Save(ctx, e)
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

	// 绑定店铺角色
	if in.BindStore == nil {
		in.BindStore = make([]*model.EmployeeBind, 0)
	}
	for i := range in.BindStore {
		if g.IsEmpty(in.BindStore[i].UserId) {
			in.BindStore[i].UserId = in.UserId
		}
	}
	errBindEmployee = s.BindStoreEmployee(ctx, in.BindStore)
	if errBindEmployee != nil {
		return errBindEmployee
	}
	return nil
}

// AddBuyerEmployee 新增员工
func (s *sStoreEmployee) AddBuyerEmployee(ctx context.Context, in *model.EmployeeAddInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		if service.StoreBase().IsCompany(ctx, service.BizCtx().GetStoreTpe(ctx)) {
			// 采购商集团新增员工，默认员工角色
			in.BindSelfRoleKey = []string{prms.RoleKeyAdmin}

			if !g.IsEmpty(in.BindSelfRoleKey) {
				in.BindCompany = []*model.EmployeeBind{
					{
						BindRoleKey: in.BindSelfRoleKey,
						BindStoreId: in.StoreId,
					},
				}
			}
			// 采购商集团新增员工，给员工分配下级店铺角色
			if g.IsEmpty(in.BindStoreId) || g.IsEmpty(in.BindRoleKey) {
				return gerror.New("请选择店铺和角色")
			}
			if in.BindStore == nil {
				in.BindStore = make([]*model.EmployeeBind, 0)
			}
			for i := range in.BindStoreId {
				in.BindStore = append(in.BindStore, &model.EmployeeBind{
					BindStoreId: in.BindStoreId[i],
					BindRoleKey: in.BindRoleKey,
				})
			}
		} else {
			// 采购商新增员工，给员工分配店铺角色
			//if g.IsEmpty(in.BindSelfRoleKey) { return gerror.New("请选择店铺和角色") }
			//此处应该为RoleKey，暂时这样简单改，后续考虑分离集团和门店的员工新增接口
			if g.IsEmpty(in.BindRoleKey) {
				return gerror.New("请选择店铺和角色")
			}
			in.BindStore = []*model.EmployeeBind{
				{
					//BindRoleKey: in.BindSelfRoleKey,
					BindRoleKey: in.BindRoleKey,
					BindStoreId: in.StoreId,
				},
			}
		}
		err := s.DoAddEmployee(ctx, in)
		if err != nil {
			return err
		}
		return nil
	})
	return errTx
}

// AddSellerEmployee 新增员工
func (s *sStoreEmployee) AddSellerEmployee(ctx context.Context, in *model.EmployeeAddInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		errMax := service.StoreFee().CheckAccountGtMax(ctx, in.StoreId)
		if errMax != nil {
			return errMax
		}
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
func (s *sStoreEmployee) EditBuyerEmployee(ctx context.Context, in *model.EmployeeEditInput) error {
	errTx := dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if g.IsEmpty(in.BindStoreId) || g.IsEmpty(in.BindRoleKey) {
			return gerror.New("请选择店铺和角色")
		}

		old, err := s.doEitEmployee(ctx, in)
		if err != nil {
			return err
		}

		// 绑定角色
		if !g.IsEmpty(in.BindSelfRoleKey) {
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
		}

		if in.BindStore == nil {
			in.BindStore = make([]*model.EmployeeBind, 0)
		}
		for i := range in.BindStoreId {
			in.BindStore = append(in.BindStore, &model.EmployeeBind{
				UserId:      uint(old.UserId),
				BindStoreId: in.BindStoreId[i],
				BindRoleKey: in.BindRoleKey,
			})
		}
		errBindEmployee := s.BindStoreEmployee(ctx, in.BindStore)
		if errBindEmployee != nil {
			return errBindEmployee
		}
		return nil
	})
	return errTx
}
func (s *sStoreEmployee) EditSellerEmployee(ctx context.Context, in *model.EmployeeEditInput) error {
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
func (s *sStoreEmployee) doEitEmployee(ctx context.Context, in *model.EmployeeEditInput) (*entity.StoreEmployee, error) {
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

// Remove 删除发票
func (s *sStoreEmployee) Remove(ctx context.Context, id any) (affected int64, err error) {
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
		for _, v := range old {
			if v.StoreId != service.BizCtx().GetStoreId(ctx) {
				return gerror.NewCode(code.AuthNoDataWPerm)
			}
			if uint(v.UserId) == service.BizCtx().GetUserId(ctx) {
				return gerror.New("不能删除自己")
			}
			query := &do.UserRoleCompanyListInput{
				Where: do.UserRoleCompany{
					UserId: v.UserId,
				},
			}
			affected, err = dao.UserRoleCompany.RemoveWhere(ctx, query)
			if err != nil {
				return err
			}
		}

		affected, err = dao.StoreEmployee.Remove(ctx, id)
		if err != nil {
			return err
		}
		return nil
	})
	return affected, errTx
}

// BindStoreEmployeeByIds 通过员工employee_ids来绑定店铺
func (s *sStoreEmployee) BindStoreEmployeeByIds(ctx context.Context, bindStoreId uint, employeeIds []uint) error {
	//如果传入绑定的员工employee_ids为空，则直接返回，不执行后续流程。空绑定。
	if len(employeeIds) == 0 {
		return nil
	}

	// 查找Ids对应的信息，主要是获取UserIds相关信息，绑定是按照用户UserId来做的
	query := &do.StoreEmployeeListInput{}
	query.WhereExt = append(query.WhereExt, &ml.WhereExt{
		Column: dao.StoreEmployee.Columns().EmployeeId,
		Val:    employeeIds,
		Symbol: ml.IN,
	})

	employeeList, listErr := dao.StoreEmployee.Find(ctx, query)

	if listErr != nil {
		return listErr
	}

	if len(employeeList) == 0 {
		return nil
	}

	bindStore := make([]*model.EmployeeBind, 0)

	for _, item := range employeeList {
		roleList, roleErr := service.UserRoleCompany().List(ctx, &do.UserRoleCompanyListInput{
			Where: do.UserRoleCompany{
				UserId: item.UserId,
			},
		})

		if roleErr != nil {
			return roleErr
		}

		bindRoleKey := make([]string, 0)
		for _, itemRole := range roleList.Items {
			role, _ := dao.StoreRole.Get(ctx, itemRole.RoleId)
			bindRoleKey = append(bindRoleKey, role.RoleKey)
		}

		//因为每个店铺里面都有相同的角色，去重即可（协商后，暂时采用这个策略）。
		//需求上，员工的角色列表，在任何店铺都保持一致，继承关系，全局生效。
		bindRoleKeyMp := make(map[string]bool)
		uniqueBindRoleKey := make([]string, 0)
		for _, roleKeyItem := range bindRoleKey {
			if _, exist := bindRoleKeyMp[roleKeyItem]; !exist {
				bindRoleKeyMp[roleKeyItem] = true
				uniqueBindRoleKey = append(uniqueBindRoleKey, roleKeyItem)
			}
		}

		bindStore = append(bindStore, &model.EmployeeBind{
			UserId:      uint(item.UserId),
			BindStoreId: bindStoreId,
			BindRoleKey: uniqueBindRoleKey,
		})

	}
	//errBindEmployee := s.BindStoreEmployee(ctx, bindStore)
	errBindEmployee := s.BindCompanyEmployee(ctx, bindStore)
	if errBindEmployee != nil {
		return errBindEmployee
	}
	return nil
}
