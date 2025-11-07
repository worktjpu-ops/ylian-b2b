package service

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type (
	IStoreBase interface {
		// Get 读取用户优惠券
		Get(ctx context.Context, id any) (out *entity.StoreBase, err error)
		// Gets 读取用户优惠券
		Gets(ctx context.Context, id any) (out []*entity.StoreBase, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreBaseListInput) (out []*entity.StoreBase, err error)
		// List 分页读取
		List(ctx context.Context, in *model.StoreBaseListInput) (out *model.StoreBaseListOutput, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (err error)
		// Edit 编辑店铺
		Edit(ctx context.Context, id *model.StoreEditInput) (err error)
		// DisableStore 禁用店铺
		DisableStore(ctx context.Context, id any) (err error)
		// EnableStore 启用店铺
		EnableStore(ctx context.Context, id any) (err error)
		// Add 创建店铺
		Add(ctx context.Context, input *model.StoreCreateInput) (storeId uint, err error)
		// DoCreate 创建店铺
		DoCreate(ctx context.Context, input *model.StoreCreateInput) (storeId uint, err error)

		// GetByName 查询数据
		GetByName(ctx context.Context, name any, storeType model.StoreTypeEnum) (out *entity.StoreBase, err error)
		// DoBuyerAudit 认证店铺
		DoBuyerAudit(ctx context.Context, in *model.BuyerStoreAuditInput) (err error)
		// BuyerAudit 认证店铺
		BuyerAudit(ctx context.Context, in *model.BuyerStoreAuditInput) (err error)

		// GetDefaultLoginStore 获取默认登录店铺
		GetDefaultLoginStore(ctx context.Context, id any) (out *entity.StoreBase, err error)
		// GetDefaultStore 获取默认登录店铺
		GetDefaultStore(ctx context.Context, userId uint) (out *entity.StoreBase, err error)
		// GetMyStoreList 店铺管理，获取我管理的店铺
		GetMyStoreList(ctx context.Context, in *model.StoreVoInput) (out *model.GlobalStoreListOutput, err error)
		// GetMyStoreListByUser 店铺管理，通过用户ID获取我管理的店铺
		GetMyStoreListByUser(ctx context.Context) (out *model.StoreVoListByUserOutput, err error)
		// GetStoreDetail 店铺管理，获取我管理的店铺
		GetStoreDetail(ctx context.Context, id any) (out *model.MyStoreInfoDetailVo, err error)
		// GetGlobalStoreList 全局获取店铺列表
		GetGlobalStoreList(ctx context.Context, in *model.GlobalStoreInput) (out *model.GlobalStoreListOutput, err error)
		// GetCoSellerOfBuyerList 获取合作供应商列表
		GetCoSellerOfBuyerList(ctx context.Context, in *model.GlobalCoStoreInput) (*model.GlobalCoStoreListOutput, error)
		// GetCoBuyerOfSellerList 获取合作采购商列表
		GetCoBuyerOfSellerList(ctx context.Context, in *model.GlobalCoStoreInput) (*model.GlobalCoStoreListOutput, error)

		// GetStoreBaseVoMap 获取店铺基本信息Map
		GetStoreBaseVoMap(ctx context.Context, storeIds []uint) (map[uint]*model.StoreBaseVo, error)
		// SearchStore 查询店铺,根据关注的数量排序
		SearchStore(ctx context.Context, in *model.SearchStoreListInput) (out *model.SearchStoreListOutput, err error)
		// SearchFavoritesStore 查询我关注的店铺,根据关注的数量排序
		SearchFavoritesStore(ctx context.Context, in *model.SearchFavoritesListInput) (out *model.SearchStoreListOutput, err error)
		// GetRecommendedBuyerList 获取平台推荐的采购商
		GetRecommendedBuyerList(ctx context.Context, in *model.SearchStoreListInput) (out *model.SearchStoreListOutput, err error)
		// GetRecommendedSellerList 获取平台推荐的供应商
		GetRecommendedSellerList(ctx context.Context, in *model.SearchStoreListInput) (out *model.SearchStoreListOutput, err error)
		// GetSellerInfoForBuyer 供应商店铺信息
		GetSellerInfoForBuyer(ctx context.Context, storeId uint) (out *model.BuyerStoreInfo, err error)
		// GetBuyerInfoForBuyer 采购商店铺信息
		GetBuyerInfoForBuyer(ctx context.Context, storeId uint) (out *model.BuyerStoreInfo, err error)
		// IsCompany 集团
		IsCompany(ctx context.Context, storeType model.StoreTypeEnum) bool
		// GetStatistics 管理数据
		GetStatistics(ctx context.Context, in *model.StoreStatisticsInput) (out *model.StoreStatisticsOutput, err error)
		// GetList 管理列表
		GetList(ctx context.Context, in *model.StoreManageListInput) (out *model.StoreManageListOutput, err error)
	}
	IStoreInfo interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreInfo, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreInfo, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreInfoListInput) (out []*entity.StoreInfo, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreInfoListInput) (out *do.StoreInfoListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreInfo) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreInfo) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetStoreInfoVoMap 获取店铺基本信息Map
		GetStoreInfoVoMap(ctx context.Context, storeIds []uint) (map[uint]*model.StoreInfoVo, error)

		// AuditState 审核状态
		AuditState(ctx context.Context, in *model.StoreAuditInput) error
		// GetAuditState 获取审核状态
		GetAuditState(ctx context.Context, id any) (model.StoreStateEnum, error)
		// GetCertState 获取认证状态
		GetCertState(ctx context.Context, id any) (model.StoreCertEnum, error)
		// IsCertPassed 判断店铺是否认证通过
		IsCertPassed(ctx context.Context, id any) error
	}
	IStoreEntry interface {
		// SaveEntryCache 供应商入驻缓存
		SaveEntryCache(ctx context.Context, userId uint, in *model.SellerStoreEntryInput) error
		// GetEntryCache 供应商入驻缓存
		GetEntryCache(ctx context.Context, userId uint) (*model.SellerStoreEntryInput, error)

		// SellerAddEntry 供应商首次入驻
		SellerAddEntry(ctx context.Context, in *model.SellerStoreEntryInput) (err error)
		// SellerEditEntry 供应商重新入驻
		SellerEditEntry(ctx context.Context, in *model.SellerStoreEntryInput) (err error)
		// DoSellerReEntryAuditPassed 供应商重新入驻回滚
		DoSellerReEntryAuditPassed(ctx context.Context, storeId uint) error
		// DoSellerReEntryAuditFailed 供应商重新入驻回滚
		DoSellerReEntryAuditFailed(ctx context.Context, storeId uint) error
		// GetMySellerEntry 获取供应商入驻信息
		GetMySellerEntry(ctx context.Context, storeId uint) (*model.SellerStoreEntryOutput, error)
		// GetEntryRecordList 分页读取
		GetEntryRecordList(ctx context.Context, in *do.StoreInfoListInput) (*do.StoreInfoListOutput, error)

		// GetMyBuyerEntry 获取采购商入驻信息
		GetMyBuyerEntry(ctx context.Context, storeId uint) (*model.BuyerStoreEntryOutput, error)
		// SaveBuyerEntryCache 采购商入驻缓存
		SaveBuyerEntryCache(ctx context.Context, userId uint, in *model.BuyerStoreEntryInput) error
		// GetBuyerEntryCache 采购商入驻缓存
		GetBuyerEntryCache(ctx context.Context, userId uint) (*model.BuyerStoreEntryInput, error)
		// BuyerAddEntry 采购商首次入驻
		BuyerAddEntry(ctx context.Context, in *model.BuyerStoreEntryInput) (err error)
		// BuyerEditEntry 采购商重新入驻
		BuyerEditEntry(ctx context.Context, in *model.BuyerStoreEntryInput) (err error)
		// BuyerGroupAddEntry 采购商首次入驻（集团）
		BuyerGroupAddEntry(ctx context.Context, in *model.BuyerStoreEntryInput) (err error)
	}
	IStoreRole interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreRole, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreRole, err error)
		// GetByKey 查询数据
		GetByKey(ctx context.Context, storeId any, roleKey any) (out *entity.StoreRole, err error)
		// GetByKeys 读取多条兑换码
		GetByKeys(ctx context.Context, storeId any, roleKey []string) (out []*entity.StoreRole, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreRoleListInput) (out []*entity.StoreRole, err error)
		// List 采购发票
		List(ctx context.Context, in *do.StoreRoleListInput) (out *do.StoreRoleListOutput, err error)
		// Add 新增发票
		Add(ctx context.Context, in *do.StoreRole) (lastInsertId int64, err error)
		// Edit 新增发票
		Edit(ctx context.Context, in *do.StoreRole) (affected int64, err error)
		// Remove 删除发票
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Init 更新初始化角色
		Init(ctx context.Context) error
		// InitRoles 初始化角色
		InitRoles(ctx context.Context, storeId any, storeType model.StoreTypeEnum) error
		// EncodeAuthPerm 编译权限
		EncodeAuthPerm(in []model.AuthPerm) string
		// GetMyList 店铺管理，获取我管理的角色
		GetMyList(ctx context.Context, in *model.StoreVoInput) (out *do.StoreRoleListOutput, err error)
		// GetRoleMp 获取角色权限
		GetRoleMp(ctx context.Context, userIds []int64, storeId uint) (map[int64][]*entity.StoreRole, error)
	}
	IUserRoleCompany interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.UserRoleCompany, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.UserRoleCompany, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserRoleCompanyListInput) (out []*entity.UserRoleCompany, err error)
		// List 采购发票
		List(ctx context.Context, in *do.UserRoleCompanyListInput) (out *do.UserRoleCompanyListOutput, err error)
		// BatchAdd 新增
		BatchAdd(ctx context.Context, in []*do.UserRoleCompany) (lastInsertId int64, err error)
		// Remove 删除发票
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreEmployee interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreEmployee, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreEmployee, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreEmployeeListInput) (out []*entity.StoreEmployee, err error)

		GetMyEmployee(ctx context.Context, id any) (out *model.EmployeeDetailVo, err error)
		// GetMyEmployeeList 分页读取员工
		GetMyEmployeeList(ctx context.Context, in *model.MyEmployeeListInput) (out *model.MyEmployeeListOutput, err error)
		// DoAddEmployee 新增员工
		DoAddEmployee(ctx context.Context, in *model.EmployeeAddInput) error
		// AddBuyerEmployee 新增员工
		AddBuyerEmployee(ctx context.Context, in *model.EmployeeAddInput) error
		// EditBuyerEmployee 编辑员工
		EditBuyerEmployee(ctx context.Context, in *model.EmployeeEditInput) error
		// AddSellerEmployee 新增员工
		AddSellerEmployee(ctx context.Context, in *model.EmployeeAddInput) error
		// EditSellerEmployee 编辑员工
		EditSellerEmployee(ctx context.Context, in *model.EmployeeEditInput) error
		// Remove 删除员工
		Remove(ctx context.Context, id any) (affected int64, err error)
		// BindStoreEmployeeByIds 通过员工employee_ids来绑定店铺
		BindStoreEmployeeByIds(ctx context.Context, bindStoreId uint, employeeIds []uint) error
	}

	IStoreEmployeeScope interface {
		// Save 新增
		Save(ctx context.Context, in *model.AddEmployeeScopeInput) error
		Get(ctx context.Context, userId, storeId uint) (*model.EmployeeScope, error)
	}
	IYlStoreEmployee interface {
		// AddEmployee 新增员工
		AddEmployee(ctx context.Context, in *model.EmployeeAddInput) error
		// EditEmployee 编辑员工
		EditEmployee(ctx context.Context, in *model.EmployeeEditInput) error
		// RemoveEmployee 删除员工
		RemoveEmployee(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreGroup interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreGroup, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreGroup, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreGroupListInput) (out []*entity.StoreGroup, err error)
		// List 采购发票
		List(ctx context.Context, in *do.StoreGroupListInput) (out *do.StoreGroupListOutput, err error)
		// Add 新增发票
		Add(ctx context.Context, in *do.StoreGroup) (lastInsertId int64, err error)
		// Edit 新增发票
		Edit(ctx context.Context, in *do.StoreGroup) (affected int64, err error)
		// Remove 删除发票
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreCompany interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCompany, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreCompany, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreCompanyListInput) (out []*entity.StoreCompany, err error)
		// List 采购发票
		List(ctx context.Context, in *do.StoreCompanyListInput) (out *do.StoreCompanyListOutput, err error)
		// Add 新增发票
		Add(ctx context.Context, in *do.StoreCompany) (lastInsertId int64, err error)
		// Edit 新增发票
		Edit(ctx context.Context, in *do.StoreCompany) (affected int64, err error)
		// Remove 删除发票
		Remove(ctx context.Context, id any) (affected int64, err error)

		// GetIdsBelongToStore 获取该店铺管理的所有店铺ID
		GetIdsBelongToStore(ctx context.Context, storeId uint, storeGroupId int64) []uint
		// CheckBelongToMeFromCtx 判断店铺是否属于我
		CheckBelongToMeFromCtx(ctx context.Context, storeId uint) error
		// GetStoreBelongToWhichCompany 返回店铺所属的集团ID（公司）
		GetStoreBelongToWhichCompany(ctx context.Context, storeId uint) (companyId uint, err error)
	}
	IStoreExpressLogistics interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out []*entity.StoreExpressLogistics, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out *do.StoreExpressLogisticsListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreExpressLogistics) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreExpressLogistics) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreShippingAddress interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreShippingAddress, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreShippingAddressListInput) (out []*entity.StoreShippingAddress, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreShippingAddressListInput) (out *do.StoreShippingAddressListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreShippingAddress) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreShippingAddress) (affected int64, err error)
		// Save 编辑
		Save(ctx context.Context, in []*entity.StoreShippingAddress) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetList 分页读取
		GetList(ctx context.Context, in *model.StoreAddressListInput) (out *model.StoreAddressListOutput, err error)
	}
	IStoreTransportItem interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreTransportItemListInput) (out []*entity.StoreTransportItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreTransportItemListInput) (out *do.StoreTransportItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreTransportItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreTransportItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreTransportType interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreTransportTypeListInput) (out []*entity.StoreTransportType, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreTransportTypeListInput) (out *do.StoreTransportTypeListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreTransportType) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreTransportType) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetFreight 获取配送区域信息及运费
		GetFreight(ctx context.Context, transportTypeId, districtId uint) (*model.StoreTransportItemVo, error)
		// CalFreight 运费计算
		CalFreight(ctx context.Context, transportTypeId, districtId uint, quantity float64, storeOrderTotal, postFreeMax float64) (*model.OrderFreightVo, error)
	}
	IStoreCart interface {
		// Stat 采购清单统计
		Stat(ctx context.Context, in *model.StoreCartPredictionInput) (out *model.StoreCartStatOutput, err error)
		// Prediction 采购清单预测列表
		Prediction(ctx context.Context, in *model.StoreCartPredictionInput) (out *model.StoreCartPredictionOutput, err error)
		// List 采购清单列表
		List(ctx context.Context, in *model.StoreCartListInput) (out *model.StoreCartOutput, err error)
		// Add 新增采购清单
		Add(ctx context.Context, in *model.StoreCartSaveInput) (err error)
		// Edit 新增采购清单
		Edit(ctx context.Context, in *model.StoreCartSaveInput) (err error)
		// Remove 删除采购清单
		Remove(ctx context.Context, storeId, itemIds any) (err error)
	}
	IStoreCartTpl interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCartTpl, err error)
		// List 采购模板列表
		List(ctx context.Context, in *model.StoreCartTplListInput) (out *model.StoreCartTplListOutput, err error)
		// Add 新增采购模板
		Add(ctx context.Context, in *do.StoreCartTpl) (err error)
		// Edit 新增采购模板
		Edit(ctx context.Context, in *do.StoreCartTpl) (err error)
		// Remove 删除采购模板
		Remove(ctx context.Context, id any) (err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreCartTplListInput) (out []*entity.StoreCartTpl, err error)
	}
	IStoreCartTplItem interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCartTplItem, err error)
		// List 采购清单列表
		List(ctx context.Context, in *model.StoreCartTplItemListInput) (out *model.StoreCartTplItemListOutput, err error)
		// Add 新增采购清单
		Add(ctx context.Context, in []*do.StoreCartTplItem) (err error)
		// Edit 新增采购清单
		Edit(ctx context.Context, in []*do.StoreCartTplItem) (err error)
		// Remove 删除采购清单
		Remove(ctx context.Context, id any) (err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreCartTplItemListInput) (out []*entity.StoreCartTplItem, err error)
	}

	IStoreInvoice interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreInvoice, err error)
		// List 采购发票
		List(ctx context.Context, in *model.StoreInvoiceListInput) (out *model.StoreInvoiceListOutput, err error)
		// Add 新增发票
		Add(ctx context.Context, in *do.StoreInvoice) (err error)
		// Edit 新增发票
		Edit(ctx context.Context, in *do.StoreInvoice) (err error)
		// Remove 删除发票
		Remove(ctx context.Context, id any) (err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreInvoiceListInput) (out []*entity.StoreInvoice, err error)
	}
	IStoreFavorites interface {
		// Get 查询数据
		Get(ctx context.Context, storeId, fStoreId any) (out *entity.StoreFavorites, err error)
		// List 采购发票
		List(ctx context.Context, in *model.StoreFavoritesListInput) (out *model.StoreFavoritesListOutput, err error)
		// Add 新增发票
		Add(ctx context.Context, in *do.StoreFavorites) (err error)
		// Edit 新增发票
		Edit(ctx context.Context, in *do.StoreFavorites) (err error)
		// Remove 删除发票
		Remove(ctx context.Context, in *model.StoreFavoritesListInput) (err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreFavoritesListInput) (out []*entity.StoreFavorites, err error)
		// FindRecommendedBuyerStoreId 获取推荐的采购商
		FindRecommendedBuyerStoreId(ctx context.Context, storeId any) (out []uint, err error)
		// CheckIsFollowed 检查是否被我关注
		CheckIsFollowed(ctx context.Context, fStoreIds []uint, storeId uint) (map[uint]bool, error)
	}
	IStoreFavoritesProduct interface {
		// List 商品SPU收藏列表
		List(ctx context.Context, in *model.StoreFavoritesProductListInput) (out *model.StoreFavoritesProductListOutput, err error)
		// Add 新增商品SPU
		Add(ctx context.Context, in *model.StoreFavoritesProductAddInput) (err error)
		// Remove 删除商品SPU
		Remove(ctx context.Context, storeId, productId any) (err error)
	}
	IStoreCustomer interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCustomer, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreCustomer, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreCustomerListInput) (out []*entity.StoreCustomer, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreCustomerListInput) (out *do.StoreCustomerListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreCustomer) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreCustomer) (affected int64, err error)
		// Remove 删除一条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// BatchRemove 删除多条记录模式
		BatchRemove(ctx context.Context, id any) (affected int64, err error)

		// GetSellerStoreIdsOfBuyer 获取采购商绑定的供应商店铺ID
		GetSellerStoreIdsOfBuyer(ctx context.Context, buyerStoreId uint) ([]uint, error)
		// GetBuyerStoreIdsOfSeller 获取供应商绑定的采购商店铺ID
		GetBuyerStoreIdsOfSeller(ctx context.Context, sellerStoreId uint) ([]uint, error)
		// GetSellerStoreIdsOfBuyerFromCtx 获取采购商绑定的供应商店铺ID，根据当前登录者
		GetSellerStoreIdsOfBuyerFromCtx(ctx context.Context) ([]uint, error)
		// InjectSellerStoreIdsOfBuyerFromCtx 获取采购商绑定的供应商店铺ID，根据当前登录者
		InjectSellerStoreIdsOfBuyerFromCtx(ctx context.Context, query *[]*ml.WhereExt, field string)
		// DownloadTpl 下载Excel模板
		DownloadTpl(ctx context.Context) error
		// ImportCustomer 导入客户信息
		ImportCustomer(ctx context.Context) (*model.SellerImportOutput, error)
		// ImportCustomerCert 导入认证信息
		ImportCustomerCert(ctx context.Context) (*model.SellerImportOutput, error)
		// AddCustomer 新增
		AddCustomer(ctx context.Context, in *model.CustomerAddInput) error
		// EditCustomer 编辑
		EditCustomer(ctx context.Context, in *model.CustomerEditInput) error
		// PreViewAtTxt 预览
		PreViewAtTxt(ctx context.Context, in *model.CustomerTxtAddInput) (*model.CustomerTxtAddOutput, error)
		// AddCustomerAtTxt 新增
		AddCustomerAtTxt(ctx context.Context, in *model.CustomerTxtAddInput) (*model.CustomerTxtAddOutput, error)
		// EditCertInfo 新增
		EditCertInfo(ctx context.Context, in *model.CustomerCertEditInput) error
		// GetCertInfo 获取认证信息
		GetCertInfo(ctx context.Context, storeId, buyerStoreId uint) (*model.CustomerCertInfo, error)
		// GetCertRecordList 获取认证记录
		GetCertRecordList(ctx context.Context, in *model.CustomerCertRecordListInput) (*model.CustomerCertRecordListOutput, error)
		// BatchBindStore 绑定采购商到供应商店铺
		BatchBindStore(ctx context.Context, in *model.BatchBindBuyerInput) error
		// UnBatchBindStore 解除绑定采购商到供应商店铺
		UnBatchBindStore(ctx context.Context, in *model.BatchBindBuyerInput) error
		// GetListForSeller 分页读取
		GetListForSeller(ctx context.Context, in *model.SearchCustomerListInput) (*model.SearchCustomerListOutput, error)
		// GetAllSimpleCustomerForSeller 读取全部客户
		GetAllSimpleCustomerForSeller(ctx context.Context, in *model.SimpleCustomerInput) ([]*model.SimpleCustomer, error)
		// ExportListForSeller 分页读取
		ExportListForSeller(ctx context.Context, in *model.SearchCustomerListInput) error
		// ExportCertTpl 下载认证模板
		ExportCertTpl(ctx context.Context, in *model.SearchCustomerListInput) error
		// GetCustomerDetail 客户详情
		GetCustomerDetail(ctx context.Context, storeId, buyerStoreId uint) (*model.SellerCustomerDetail, error)
		// GetListForBuyer 分页读取
		GetListForBuyer(ctx context.Context, in *model.BuyerCustomerListInput) (*model.BuyerCustomerListOutput, error)
	}
	IStoreReport interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreReport, err error)
		// List 分页读取
		List(ctx context.Context, in *model.StoreReportListInput) (out *model.StoreReportListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *model.StoreReportAddInput) (out *model.StoreReportAddOutput, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *model.StoreReportEditInput) (out *model.StoreReportEditOutput, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreReportListInput) (out []*entity.StoreReport, err error)
	}
	IStoreCustomerApply interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCustomerApply, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreCustomerApply, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreCustomerApplyListInput) (out []*entity.StoreCustomerApply, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreCustomerApplyListInput) (out *do.StoreCustomerApplyListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreCustomerApply) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreCustomerApply) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// SellerAudit 审核
		SellerAudit(ctx context.Context, in *entity.StoreCustomerApply) error
		// GetListForSeller 获取客户申请
		GetListForSeller(ctx context.Context, in *model.SellerCustomerApplyListInput) (*model.SellerCustomerApplyListOutput, error)
		// BuyerAudit 审核
		BuyerAudit(ctx context.Context, in *entity.StoreCustomerApply) error
		// GetListForBuyer 分页读取
		GetListForBuyer(ctx context.Context, in *model.BuyerCustomerApplyListInput) (*model.BuyerCustomerApplyListOutput, error)
	}
	IStoreCustomerScope interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCustomerScope, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreCustomerScope, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreCustomerScopeListInput) (out []*entity.StoreCustomerScope, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreCustomerScopeListInput) (out *do.StoreCustomerScopeListOutput, err error)
		// Save 新增
		Save(ctx context.Context, in *model.AddCustomerVisibleScopeInput) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// GetCustomerVisibleScopeMp 获取客户可见范围
		GetCustomerVisibleScopeMp(ctx context.Context, storeId uint, buyerStoreIds []uint) (map[uint][]*model.CustomerVisibleScopeVo, error)
		// GetSellerVisibleScopeTypeMp 获取卖家在客户可见范围内的可见类型
		GetSellerVisibleScopeTypeMp(ctx context.Context, storeId uint, buyerStoreIds []uint) (map[uint]model.VisibleScopeEnum, error)
	}
	IStorePayActivity interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StorePayActivity, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StorePayActivity, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StorePayActivityListInput) (out []*entity.StorePayActivity, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StorePayActivityListInput) (out *do.StorePayActivityListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StorePayActivity) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StorePayActivity) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreProtocolPrice interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreProtocolPriceListInput) (out []*entity.StoreProtocolPrice, err error)
		// GetH5ListForSeller 分页读取
		GetH5ListForSeller(ctx context.Context, in *model.SellerProtocolPriceListInput) (*model.SellerH5ProtocolPriceListOutput, error)
		// GetPcListForSeller 分页读取
		GetPcListForSeller(ctx context.Context, in *model.SellerProtocolPriceListInput) (*model.SellerPcProtocolPriceListOutput, error)
		// AddForSeller 新增
		AddForSeller(ctx context.Context, in []*model.ProtocolPriceSave) error
		// EditForSeller 编辑
		EditForSeller(ctx context.Context, in []*model.ProtocolPriceSave) error
		// RemoveForSeller 删除多条记录模式
		RemoveForSeller(ctx context.Context, id []*model.ProtocolPriceKey) error
		// DealSkusForBuyer 根据协议价批量处理商品价格
		DealSkusForBuyer(ctx context.Context, in []*entity.ProductItem) error
		// DealSkuForBuyer 根据协议价处理商品价格
		DealSkuForBuyer(ctx context.Context, in *entity.ProductItem) (affected int64, err error)
		// InjectForStoreOrder 为店铺的订单商品注入协议价
		InjectForStoreOrder(ctx context.Context, in map[uint]map[int]*model.StoreItemForOrderVo) error
		// InjectSkuListExtra 为店铺的商品列表注入协议价或客群价
		InjectSkuListExtra(ctx context.Context, out *model.SellerSkuListOutput) error
	}
	IStoreMemberPrice interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreMemberPriceListInput) (out []*entity.StoreMemberPrice, err error)
		// GetListByTagForSeller 分页读取
		GetListByTagForSeller(ctx context.Context, in *model.SellerMemberPriceListInput) (*model.SellerMemberPriceListOutput, error)
		// SaveForSeller 新增
		SaveForSeller(ctx context.Context, in []*model.MemberPriceSave) error
		// RemoveForSeller 删除多条记录模式
		RemoveForSeller(ctx context.Context, id []*model.MemberPriceKey) error
		// DealSkusForBuyer 根据协议价批量处理商品价格
		DealSkusForBuyer(ctx context.Context, in []*entity.ProductItem) error
		// DealSkuForBuyer 根据协议价处理商品价格
		DealSkuForBuyer(ctx context.Context, in *entity.ProductItem) (affected int64, err error)
		// InjectForStoreOrder 为店铺的订单商品注入协议价
		InjectForStoreOrder(ctx context.Context, in map[uint]*model.StoreItemForOrderVo) error
	}
	IStoreTag interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreTag, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreTag, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreTagListInput) (out []*entity.StoreTag, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreTagListInput) (out *do.StoreTagListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *model.SellerTagAdd) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *model.SellerTagEdit) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// UpdateState 更新状态
		UpdateState(ctx context.Context, id any, state model.TagStateEnum) (affected int64, err error)
		// UpdateFreeState 更新状态
		UpdateFreeState(ctx context.Context, id any, state model.FreeStateEnum) (affected int64, err error)
		// GetListForSeller 分页读取
		GetListForSeller(ctx context.Context, in *model.SellerTagListInput) (*do.StoreTagListOutput, error)
		// GetTagDetail 获取标签详情
		GetTagDetail(ctx context.Context, storeId uint, tagId uint64) (*model.SellerTagDetail, error)
		// BindTagToCustomer 绑定标签到客户
		BindTagToCustomer(ctx context.Context, storeId uint, tagIds []int64, buyerStoreId uint) error
		// GetTagCustomerList 获取绑定客户列表
		GetTagCustomerList(ctx context.Context, in *model.SellerTagCustomerListInput) (*model.SellerTagCustomerListOutput, error)
		// GetCustomerTag 获取客户标签
		GetCustomerTag(ctx context.Context, storeId uint, buyerStoreId uint) ([]*entity.StoreTag, error)
		// GetCustomerTagMap 获取客户标签
		GetCustomerTagMap(ctx context.Context, storeId uint, buyerStoreIds []uint) (map[uint][]*entity.StoreTag, error)
		// IsBuyerInCustomerTag 判断采购商是否在标签里面
		IsBuyerInCustomerTag(ctx context.Context, storeId uint, buyerStoreId uint) ([]*entity.StoreTag, error)
		// GetListForAdmin 获取标签
		GetListForAdmin(ctx context.Context, in *model.TagListInput) (out model.TagListOutput, err error)
	}
	IStoreCache interface {
		// Get 查询数据
		Get(ctx context.Context, key string) (out *entity.StoreCache, err error)
		// Save 新增
		Save(ctx context.Context, in *do.StoreCache) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, key string) error
	}
	IStoreCoCity interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreCoCity, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreCoCity, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreCoCityListInput) (out []*entity.StoreCoCity, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreCoCityListInput) (out *do.StoreCoCityListOutput, err error)
		// Save 新增
		Save(ctx context.Context, in []*entity.StoreCoCity) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreBusCategory interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreBusCategory, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreBusCategory, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreBusCategoryListInput) (out []*entity.StoreBusCategory, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreBusCategoryListInput) (out *do.StoreBusCategoryListOutput, err error)
		// Save 新增
		Save(ctx context.Context, in []*entity.StoreBusCategory) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IStoreSetup interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreSetup, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreSetup, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreSetupListInput) (out []*entity.StoreSetup, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreSetupListInput) (out *do.StoreSetupListOutput, err error)
		// Save 新增
		Save(ctx context.Context, in *do.StoreSetup) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		GetOrderMustProcess(ctx context.Context) []uint
	}
	IStoreConfig interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreConfig, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreConfig, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreConfigListInput) (out []*entity.StoreConfig, err error)
		// List 分页读取
		List(ctx context.Context, in *model.StoreConfigListInput) (out *model.StoreConfigListOutput, err error)
		// Save 新增
		Save(ctx context.Context, in *do.StoreConfig) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetCreditAmount 获取赊账额度
		GetCreditAmount(ctx context.Context, in *model.StoreConfigInput) (res float64, err error)
		// SetCreditAmount 设置赊账额度
		SetCreditAmount(ctx context.Context, in *model.StoreConfigEditInput) (err error)
		// CreateCreditAmount 创建赊账额度的配置项
		CreateCreditAmount(ctx context.Context, in *model.StoreConfigEditInput) (err error)
		// GetSettlementType 获取结算方式
		GetSettlementType(ctx context.Context, in *model.StoreConfigInput) (res string, err error)
		// SetSettlementType 设置结算方式
		SetSettlementType(ctx context.Context, in *model.StoreConfigEditInput) (err error)
		// CreateSettlementType 创建结算方式的配置项目
		CreateSettlementType(ctx context.Context, in *model.StoreConfigEditInput) (err error)
		// GetOrderAutoAudit 获取订单自动审核的状态
		GetOrderAutoAudit(ctx context.Context, in *model.StoreConfigInput) (res bool, err error)
		// SetOrderAutoAudit 设置订单自动审核的状态
		SetOrderAutoAudit(ctx context.Context, in *model.StoreConfigEditInput) (err error)
		// CreateOrderAutoAudit 创建订单自动审核状态的配置项
		CreateOrderAutoAudit(ctx context.Context, in *model.StoreConfigEditInput) (err error)
		// MyPaymentType 获取我的结算信息（供应商自身的配置）
		MyPaymentType(ctx context.Context, storeId uint) (out *model.StoreConfigPaymentTypeOutput, err error)
		// UpdateIsEnablePay 更新付款的开关（供应商自身的配置）
		UpdateIsEnablePay(ctx context.Context, in *model.StoreUpdateIsEnablePayInput) (err error)
		// GetPaymentType 获取支付方式
		GetPaymentType(ctx context.Context, in *model.StoreConfigInput) (typeId, channel []uint, err error)
	}
	IStoreFeeApply interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreFeeApply, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreFeeApply, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreFeeApplyListInput) (out []*entity.StoreFeeApply, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreFeeApplyListInput) (out *do.StoreFeeApplyListOutput, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// Apply 申请费用订阅
		Apply(ctx context.Context, in *model.FeeApplyAddInput) (string, error)
		// AuditApply 审核费用订阅申请
		AuditApply(ctx context.Context, applyId string, state model.FeeApplyStateEnum) error
		// GetApplyDetail 获取费用订阅申请详情
		GetApplyDetail(ctx context.Context, applyId string) (*model.FeeApplyDetail, error)
		// GetApplyList 获取费用订阅申请列表
		GetApplyList(ctx context.Context, in *model.FeeApplyListInput) (*model.FeeApplyListOutput, error)
	}
	IStoreFee interface {
		// Get 查询数据
		Get(ctx context.Context, id any) (out *entity.StoreFee, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.StoreFee, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.StoreFeeListInput) (out []*entity.StoreFee, err error)
		// List 分页读取
		List(ctx context.Context, in *do.StoreFeeListInput) (out *do.StoreFeeListOutput, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Add 新增费用服务
		Add(ctx context.Context, in *model.FeeSrvAddInput) error
		// UpdateState 更新费用服务状态
		UpdateState(ctx context.Context, feeId int64, state model.FeeStateEnum) error
		// AddPcTrialRecord 添加pc试用申请
		AddPcTrialRecord(ctx context.Context, storeId uint) error
		// SetDefaultAccountMax 创建供应商时，设置默认账号最大数量
		SetDefaultAccountMax(ctx context.Context, storeId uint) error
		// GetAccountMax 获取账号最大数量
		GetAccountMax(ctx context.Context, storeId uint) (int, error)
		// CheckAccountGtMax 检查账号是否超过最大数量
		CheckAccountGtMax(ctx context.Context, storeId uint) error
		// CheckUsePc 检查是否能够试用pc专业版
		CheckUsePc(ctx context.Context, storeId uint) (bool, error)
		// GetStoreFee 获取付费配置
		GetStoreFee(ctx context.Context, storeId uint) (*model.FeeSrv, error)
		// GetPlatformFee 获取平台费用
		GetPlatformFee(ctx context.Context, storeId uint) (*model.PlatformFee, error)
		// GetBaseSrvFee 获取基础服务费用
		GetBaseSrvFee(ctx context.Context, storeId uint) (*model.BaseSrvFee, error)
		ConvPayChannel(in *model.ConvPayChannelInput) model.YlPayChannelEnum
		// GetYlPayRatioCfg 获取颖链支付费用配置
		GetYlPayRatioCfg(ctx context.Context, channel model.YlPayChannelEnum, storeId uint) (*model.YlPayRatioCfg, error)
		GetStoreFeeList(ctx context.Context, in *model.StoreFeeListInput) (*model.StoreFeeListOutput, error)
		GetStoreFeeSrvList(ctx context.Context, in *model.StoreFeeSrvListInput) (*model.StoreFeeSrvListOutput, error)
	}
)

var (
	localStoreExpressLogistics IStoreExpressLogistics
	localStoreShippingAddress  IStoreShippingAddress
	localStoreTransportItem    IStoreTransportItem
	localStoreTransportType    IStoreTransportType
	localStoreCart             IStoreCart
	localStoreCartTpl          IStoreCartTpl
	localStoreCartTplItem      IStoreCartTplItem
	localStoreBase             IStoreBase
	localStoreInfo             IStoreInfo
	localStoreInvoice          IStoreInvoice
	localStoreFavorites        IStoreFavorites
	localStoreFavoritesProduct IStoreFavoritesProduct
	localStoreRole             IStoreRole
	localStoreGroup            IStoreGroup
	localStoreCompany          IStoreCompany
	localStoreEmployee         IStoreEmployee
	localStoreEmployeeScope    IStoreEmployeeScope
	localStoreCustomer         IStoreCustomer
	localStoreCustomerApply    IStoreCustomerApply
	localStoreCustomerScope    IStoreCustomerScope
	localStorePayActivity      IStorePayActivity
	localStoreProtocolPrice    IStoreProtocolPrice
	localStoreMemberPrice      IStoreMemberPrice
	localStoreTag              IStoreTag
	localStoreCache            IStoreCache
	localStoreEntry            IStoreEntry
	localStoreCoCity           IStoreCoCity
	localStoreBusCategory      IStoreBusCategory
	localStoreSetup            IStoreSetup
	localStoreConfig           IStoreConfig
	localStoreReport           IStoreReport
	localStoreFeeApply         IStoreFeeApply
	localStoreFee              IStoreFee
	localYlStoreEmployee       IYlStoreEmployee
)

func StoreExpressLogistics() IStoreExpressLogistics {
	if localStoreExpressLogistics == nil {
		panic("implement not found for interface IStoreExpressLogistics, forgot register?")
	}
	return localStoreExpressLogistics
}

func RegisterStoreExpressLogistics(i IStoreExpressLogistics) {
	localStoreExpressLogistics = i
}

func StoreShippingAddress() IStoreShippingAddress {
	if localStoreShippingAddress == nil {
		panic("implement not found for interface IStoreShippingAddress, forgot register?")
	}
	return localStoreShippingAddress
}

func RegisterStoreShippingAddress(i IStoreShippingAddress) {
	localStoreShippingAddress = i
}

func StoreTransportItem() IStoreTransportItem {
	if localStoreTransportItem == nil {
		panic("implement not found for interface IStoreTransportItem, forgot register?")
	}
	return localStoreTransportItem
}

func RegisterStoreTransportItem(i IStoreTransportItem) {
	localStoreTransportItem = i
}

func StoreTransportType() IStoreTransportType {
	if localStoreTransportType == nil {
		panic("implement not found for interface IStoreTransportType, forgot register?")
	}
	return localStoreTransportType
}

func RegisterStoreTransportType(i IStoreTransportType) {
	localStoreTransportType = i
}

func StoreCart() IStoreCart {
	if localStoreCart == nil {
		panic("implement not found for interface IStoreCart, forgot register?")
	}
	return localStoreCart
}

func RegisterStoreCart(i IStoreCart) {
	localStoreCart = i
}

func StoreCartTpl() IStoreCartTpl {
	if localStoreCartTpl == nil {
		panic("implement not found for interface IStoreCartTpl, forgot register?")
	}
	return localStoreCartTpl
}

func RegisterStoreCartTpl(i IStoreCartTpl) {
	localStoreCartTpl = i
}

func StoreCartTplItem() IStoreCartTplItem {
	if localStoreCartTplItem == nil {
		panic("implement not found for interface IStoreCartTplItem, forgot register?")
	}
	return localStoreCartTplItem
}

func RegisterStoreCartTplItem(i IStoreCartTplItem) {
	localStoreCartTplItem = i
}

func StoreBase() IStoreBase {
	if localStoreBase == nil {
		panic("implement not found for interface IStoreBase, forgot register?")
	}
	return localStoreBase
}

func RegisterStoreBase(i IStoreBase) {
	localStoreBase = i
}

func StoreInfo() IStoreInfo {
	if localStoreInfo == nil {
		panic("implement not found for interface IStoreInfo, forgot register?")
	}
	return localStoreInfo
}

func RegisterStoreInfo(i IStoreInfo) {
	localStoreInfo = i
}

func StoreInvoice() IStoreInvoice {
	if localStoreInvoice == nil {
		panic("implement not found for interface IStoreBase, forgot register?")
	}
	return localStoreInvoice
}

func RegisterStoreInvoice(i IStoreInvoice) {
	localStoreInvoice = i
}

func StoreFavorites() IStoreFavorites {
	if localStoreFavorites == nil {
		panic("implement not found for interface IStoreFavorites, forgot register?")
	}
	return localStoreFavorites
}

func RegisterStoreFavorites(i IStoreFavorites) {
	localStoreFavorites = i
}

func StoreFavoritesProduct() IStoreFavoritesProduct {
	if localStoreFavoritesProduct == nil {
		panic("implement not found for interface IStoreFavoritesProduct, forgot register?")
	}
	return localStoreFavoritesProduct
}

func RegisterStoreFavoritesProduct(i IStoreFavoritesProduct) {
	localStoreFavoritesProduct = i
}

func StoreRole() IStoreRole {
	if localStoreRole == nil {
		panic("implement not found for interface IStoreRole, forgot register?")
	}
	return localStoreRole
}

func RegisterStoreRole(i IStoreRole) {
	localStoreRole = i
}

func StoreGroup() IStoreGroup {
	if localStoreGroup == nil {
		panic("implement not found for interface IStoreGroup, forgot register?")
	}
	return localStoreGroup
}

func RegisterStoreGroup(i IStoreGroup) {
	localStoreGroup = i
}

func StoreCompany() IStoreCompany {
	if localStoreCompany == nil {
		panic("implement not found for interface IStoreCompany, forgot register?")
	}
	return localStoreCompany
}

func RegisterStoreCompany(i IStoreCompany) {
	localStoreCompany = i
}

func StoreEmployee() IStoreEmployee {
	if localStoreEmployee == nil {
		panic("implement not found for interface IStoreEmployee, forgot register?")
	}
	return localStoreEmployee
}

func RegisterStoreEmployee(i IStoreEmployee) {
	localStoreEmployee = i
}
func StoreEmployeeScope() IStoreEmployeeScope {
	if localStoreEmployeeScope == nil {
		panic("implement not found for interface IStoreEmployeeScope, forgot register?")
	}
	return localStoreEmployeeScope
}

func RegisterStoreEmployeeScope(i IStoreEmployeeScope) {
	localStoreEmployeeScope = i
}

func StoreCustomer() IStoreCustomer {
	if localStoreCustomer == nil {
		panic("implement not found for interface IStoreCustomer, forgot register?")
	}
	return localStoreCustomer
}

func RegisterStoreCustomer(i IStoreCustomer) {
	localStoreCustomer = i
}

func StoreReport() IStoreReport {
	if localStoreReport == nil {
		panic("implement not found for interface IStoreReport, forgot register?")
	}
	return localStoreReport
}

func RegisterStoreReport(i IStoreReport) {
	localStoreReport = i
}

func StoreCustomerApply() IStoreCustomerApply {
	if localStoreCustomerApply == nil {
		panic("implement not found for interface IStoreCustomerApply, forgot register?")
	}
	return localStoreCustomerApply
}

func RegisterStoreCustomerApply(i IStoreCustomerApply) {
	localStoreCustomerApply = i
}
func StoreCustomerScope() IStoreCustomerScope {
	if localStoreCustomerScope == nil {
		panic("implement not found for interface IStoreCustomerScope, forgot register?")
	}
	return localStoreCustomerScope
}

func RegisterStoreCustomerScope(i IStoreCustomerScope) {
	localStoreCustomerScope = i
}
func StorePayActivity() IStorePayActivity {
	if localStorePayActivity == nil {
		panic("implement not found for interface IStorePayActivity, forgot register?")
	}
	return localStorePayActivity
}

func RegisterStorePayActivity(i IStorePayActivity) {
	localStorePayActivity = i
}

func StoreProtocolPrice() IStoreProtocolPrice {
	if localStoreProtocolPrice == nil {
		panic("implement not found for interface IStoreProtocolPrice, forgot register?")
	}
	return localStoreProtocolPrice
}

func RegisterStoreProtocolPrice(i IStoreProtocolPrice) {
	localStoreProtocolPrice = i
}

func StoreMemberPrice() IStoreMemberPrice {
	if localStoreMemberPrice == nil {
		panic("implement not found for interface IStoreMemberPrice, forgot register?")
	}
	return localStoreMemberPrice
}

func RegisterStoreMemberPrice(i IStoreMemberPrice) {
	localStoreMemberPrice = i
}

func StoreTag() IStoreTag {
	if localStoreTag == nil {
		panic("implement not found for interface IStoreTag, forgot register?")
	}
	return localStoreTag
}

func RegisterStoreTag(i IStoreTag) {
	localStoreTag = i
}

func StoreCache() IStoreCache {
	if localStoreCache == nil {
		panic("implement not found for interface IStoreCache, forgot register?")
	}
	return localStoreCache
}

func RegisterStoreCache(i IStoreCache) {
	localStoreCache = i
}

func StoreEntry() IStoreEntry {
	if localStoreEntry == nil {
		panic("implement not found for interface IStoreEntry, forgot register?")
	}
	return localStoreEntry
}

func RegisterStoreEntry(i IStoreEntry) {
	localStoreEntry = i
}

func StoreCoCity() IStoreCoCity {
	if localStoreCoCity == nil {
		panic("implement not found for interface IStoreCoCity, forgot register?")
	}
	return localStoreCoCity
}

func RegisterStoreCoCity(i IStoreCoCity) {
	localStoreCoCity = i
}

func StoreBusCategory() IStoreBusCategory {
	if localStoreBusCategory == nil {
		panic("implement not found for interface IStoreBusCategory, forgot register?")
	}
	return localStoreBusCategory
}

func RegisterStoreBusCategory(i IStoreBusCategory) {
	localStoreBusCategory = i
}

func StoreSetup() IStoreSetup {
	if localStoreSetup == nil {
		panic("implement not found for interface IStoreSetup, forgot register?")
	}
	return localStoreSetup
}

func RegisterStoreSetup(i IStoreSetup) {
	localStoreSetup = i
}

func StoreConfig() IStoreConfig {
	if localStoreConfig == nil {
		panic("implement not found for interface IStoreConfig, forgot register?")
	}
	return localStoreConfig
}

func RegisterStoreConfig(i IStoreConfig) {
	localStoreConfig = i
}

func StoreFeeApply() IStoreFeeApply {
	if localStoreFeeApply == nil {
		panic("implement not found for interface IStoreFeeApply, forgot register?")
	}
	return localStoreFeeApply
}

func RegisterStoreFeeApply(i IStoreFeeApply) {
	localStoreFeeApply = i
}

func StoreFee() IStoreFee {
	if localStoreFee == nil {
		panic("implement not found for interface IStoreFee, forgot register?")
	}
	return localStoreFee
}

func RegisterStoreFee(i IStoreFee) {
	localStoreFee = i
}

func YlStoreEmployee() IYlStoreEmployee {
	if localYlStoreEmployee == nil {
		panic("implement not found for interface IStoreFee, forgot register?")
	}
	return localYlStoreEmployee
}

func RegisterYlStoreEmployee(i IYlStoreEmployee) {
	localYlStoreEmployee = i
}
