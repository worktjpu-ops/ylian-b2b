package service

import (
	"context"

	"yinglianai.com/api/account"

	"yinglianai.com/api/pt"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IUserTagGroup interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserTagGroupListInput) (out []*entity.UserTagGroup, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserTagGroupListInput) (out *do.UserTagGroupListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserTagGroup) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserTagGroup) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Tree
		Tree(ctx context.Context, req *do.UserTagGroupListInput) (res []*account.UserTagGroupTreeRes, err error)
	}
	IUserVoucher interface {
		// Get 读取用户优惠券
		Get(ctx context.Context, id any) (out *entity.UserVoucher, err error)
		// Gets 读取多条用户优惠券
		Gets(ctx context.Context, id any) (list []*entity.UserVoucher, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserVoucherListInput) (out []*entity.UserVoucher, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserVoucherListInput) (out *do.UserVoucherListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserVoucher) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserVoucher) (affected int64, err error)
		// Edit 编辑
		EditWhere(ctx context.Context, where *do.UserVoucherListInput, in *do.UserVoucher) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Save 保存
		Save(ctx context.Context, in *do.UserVoucher) (affected int64, err error)
		// List 分页读取
		GetList(ctx context.Context, in *do.UserVoucherListInput) (output *model.UserVoucherListOutput, err error)
		// GetLists 获取用户优惠券列表
		GetLists(ctx context.Context, voucherListReq *shop.UserVoucherListReq) (voucherResPage *model.UserVoucherListOutput, err error)
		// GetEachVoucherNum 获取每种状态的优惠券数量
		GetEachVoucherNum(ctx context.Context, voucherStateId, userId uint) (*shop.GetVoucherNumRes, error)
	}
	IUserDistribution interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserDistributionListInput) (out []*entity.UserDistribution, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserDistributionListInput) (out *do.UserDistributionListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserDistribution) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserDistribution) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetList 获取用户分销列表
		GetList(ctx context.Context, input *do.UserDistributionListInput) (*model.UserDistributionOutput, error)
		// GetChildNum 获取子用户数量
		GetChildNum(ctx context.Context, userId uint, startTime, endTime int64) (int, error)
		// InitDistributionUser 添加
		// 添加分销用户记录 - 推广员记录
		InitDistributionUser(ctx context.Context, userParentId uint, userActive bool) bool
		// 添加用户关系
		AddPlantformUser(ctx context.Context, plantformUser *do.UserDistribution) bool
		// 添加分销用户
		AddDistribution(ctx context.Context, userDistribution *do.UserDistribution) bool
	}
	IUserTagBase interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserTagBaseListInput) (out []*entity.UserTagBase, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserTagBaseListInput) (out *do.UserTagBaseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserTagBase) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserTagBase) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IUserInfo interface {
		// Get 根据编号读取活动信息
		Get(ctx context.Context, id any) (out *entity.UserInfo, err error)
		// Gets 根据编号读取读取多条活动信息
		Gets(ctx context.Context, id any) (list []*entity.UserInfo, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserInfoListInput) (out []*entity.UserInfo, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserInfoListInput) (out *do.UserInfoListOutput, err error)
		GetList(ctx context.Context, in *model.UserInfoListInput) (*model.UserInfoListOutput, error)
		// Add 新增
		Add(ctx context.Context, in *do.UserInfo) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserInfo) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// PassWordEdit 修改密码
		PassWordEdit(ctx context.Context, userId uint, userPassword string) (bool, error)
		// GetUserData 用户详细信息表
		GetUserData(ctx context.Context, userId uint) (userInfoOutput *model.UserInfoOutput, err error)
		// GetUserInfoMap 获取用户信息Map
		GetUserInfoMap(ctx context.Context, userIds []uint) (map[uint]*entity.UserInfo, error)
	}
	IUserBase interface {
		// Get 根据编号读取活动信息
		Get(ctx context.Context, id any) (out *entity.UserBase, err error)
		// Gets 根据编号读取读取多条活动信息
		Gets(ctx context.Context, id any) (list []*entity.UserBase, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserBaseListInput) (out []*entity.UserBase, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserBaseListInput) (out *do.UserBaseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserBase) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserBase) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetByAccount 根据用户名
		GetByAccount(ctx context.Context, userAccount string, userType model.UserTypeEnum) (*entity.UserBase, error)
	}
	IUser interface {
		// GetPermissions 权限
		GetPermissions(ctx context.Context) (out []string, err error)
		// MyInfo 采购商用户信息
		MyInfo(ctx context.Context) (out *model.MyInfoVo, err error)
		// BuyerMyStat 采购商统计数据
		BuyerMyStat(ctx context.Context) (out *model.BuyerMyStatVo, err error)
		// SellerMyStat 供应商统计数据
		SellerMyStat(ctx context.Context) (out *model.SellerMyStatVo, err error)

		// UserEdit 修改用户信息
		UserEdit(ctx context.Context, userinfo *do.UserInfo) (affected int64, err error)
		// ReBindMobile 重新绑定手机号
		ReBindMobile(ctx context.Context, user *entity.UserBase, userIntl string, phone string) (*model.LoginOutput, error)
		// ReBindMobile 强制重新绑定手机号，无需验证码及token
		ReBindMobileForce(ctx context.Context, user *entity.UserBase, userIntl string, phone string) error
		// SaveCertificate 保存用户认证信息
		SaveCertificate(ctx context.Context, userInfo *do.UserInfo) (bool, error)
		// SoftRemove 修改用户信息
		SoftRemove(ctx context.Context, userId interface{}) error
		WechatBind(ctx context.Context, in *model.UserWechatBindInput) error
		WechatUnbind(ctx context.Context, in *model.UserWechatUnbindInput) error
	}
	IUserAdmin interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserAdminListInput) (out []*entity.UserAdmin, err error)
		// FindOne 查询活动数据
		FindOne(ctx context.Context, in *do.UserAdminListInput) (out *entity.UserAdmin, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserAdminListInput) (out *do.UserAdminListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserAdmin) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserAdmin) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IUserMessage interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserMessageListInput) (out []*entity.UserMessage, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserMessageListInput) (out *do.UserMessageListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserMessage) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserMessage) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetMsgCount 信消息数量
		GetMsgCount(ctx context.Context, in *model.MsgCountInput) (out *model.UserMessageVo, err error)
		// GetList 获取用户消息列表
		GetList(ctx context.Context, input *do.UserMessageListInput) (output *model.UserMessageOutput, err error)
		// getById 获取用户消息详情
		GetById(ctx context.Context, messageId, userId uint) (*entity.UserMessage, error)
		// setRead 设置消息为已读
		SetRead(ctx context.Context, messageId, userOtherId, userId uint) (bool, error)
		// addMessage 添加消息
		AddMessage(ctx context.Context, messageAddInput *model.UserMessageAddInput, userId uint) (*model.UserMessageVo, error)
		// ListChatMsg 读取聊天消息
		ListChatMsg(ctx context.Context, req *do.UserMessageListInput) (messageResPage *model.MessageOutput, err error)
		// SendSysNotice 发送系统通知
		SendSysNotice(ctx context.Context, adminUserId, userId int, msgContent string, msgType int) error
		// 获取通知消息
		GetPlantFromNotice(ctx context.Context, userId uint) (*model.MessageNoticeVo, error)
		// 清除通知消息
		ClearNotice(ctx context.Context, userId uint) (bool, error)
		// 获取消息数量
		GetMessageNum(ctx context.Context, input *do.UserMessageListInput) (*model.UserMessageVo, error)
	}
	IUserProductBrowse interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserProductBrowseListInput) (out []*entity.UserProductBrowse, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserProductBrowseListInput) (out *do.UserProductBrowseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserProductBrowse) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserProductBrowse) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetList 获取用户浏览记录
		GetList(ctx context.Context, in *model.UserProductBrowseListInput) (*model.BuyerProductBrowseListOutput, error)
	}
	IUserSearchHistory interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserSearchHistoryListInput) (out []*entity.UserSearchHistory, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserSearchHistoryListInput) (out *do.UserSearchHistoryListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserSearchHistory) (err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserSearchHistory) (err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetSearchInfo 返回搜索关键词
		GetSearchInfo(ctx context.Context) (*pt.BuyerPtSearchHistoryRes, error)
	}
	IUserDeliveryAddress interface {
		// Get 读取用户地址
		Get(ctx context.Context, id any) (out *entity.UserDeliveryAddress, err error)
		// Gets 读取多条用户地址
		Gets(ctx context.Context, id any) (list []*entity.UserDeliveryAddress, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserDeliveryAddressListInput) (out []*entity.UserDeliveryAddress, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserDeliveryAddressListInput) (out *do.UserDeliveryAddressListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserDeliveryAddress) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserDeliveryAddress) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// MoveAddressToStore 移动地址到店铺
		MoveAddressToStore(ctx context.Context, ids []int64, userId, storeId uint) error
	}
	IUserInvoice interface {
		// Get 读取兑换码
		Get(ctx context.Context, id any) (out *entity.UserInvoice, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.UserInvoice, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserInvoiceListInput) (out []*entity.UserInvoice, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserInvoiceListInput) (out *do.UserInvoiceListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserInvoice) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserInvoice) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IUserFavoritesItem interface {
		// Get 读取兑换码
		Get(ctx context.Context, id any) (out *entity.UserFavoritesItem, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.UserFavoritesItem, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserFavoritesItemListInput) (out []*entity.UserFavoritesItem, err error)
		// Find 查询数据
		FindOne(ctx context.Context, in *do.UserFavoritesItemListInput) (out *entity.UserFavoritesItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserFavoritesItemListInput) (out *do.UserFavoritesItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserFavoritesItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserFavoritesItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		GetList(ctx context.Context, req *do.UserFavoritesItemListInput) (res *do.ProductItemListOutput, err error)
	}
	IUserLevel interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserLevelListInput) (out []*entity.UserLevel, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserLevelListInput) (out *do.UserLevelListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserLevel) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserLevel) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetUserLevelRateMap
		GetUserLevelRateMap(ctx context.Context) map[uint]float64
	}
	IUserBindConnect interface {
		// GetByBindId 读取兑换码
		GetByBindId(ctx context.Context, id any, userType model.UserTypeEnum) (out *entity.UserBindConnect, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserBindConnectListInput) (out []*entity.UserBindConnect, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserBindConnectListInput) (out *do.UserBindConnectListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserBindConnect) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserBindConnect) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localUserDistribution    IUserDistribution
	localUserTagBase         IUserTagBase
	localUserTagGroup        IUserTagGroup
	localUserVoucher         IUserVoucher
	localUser                IUser
	localUserAdmin           IUserAdmin
	localUserInfo            IUserInfo
	localUserBase            IUserBase
	localUserSearchHistory   IUserSearchHistory
	localUserDeliveryAddress IUserDeliveryAddress
	localUserInvoice         IUserInvoice
	localUserMessage         IUserMessage
	localUserProductBrowse   IUserProductBrowse
	localUserFavoritesItem   IUserFavoritesItem
	localUserLevel           IUserLevel
	localUserBindConnect     IUserBindConnect
	localUserRoleCompany     IUserRoleCompany
)

func UserDeliveryAddress() IUserDeliveryAddress {
	if localUserDeliveryAddress == nil {
		panic("implement not found for interface IUserDeliveryAddress, forgot register?")
	}
	return localUserDeliveryAddress
}

func RegisterUserDeliveryAddress(i IUserDeliveryAddress) {
	localUserDeliveryAddress = i
}

func UserInvoice() IUserInvoice {
	if localUserInvoice == nil {
		panic("implement not found for interface IUserInvoice, forgot register?")
	}
	return localUserInvoice
}

func RegisterUserInvoice(i IUserInvoice) {
	localUserInvoice = i
}

func UserMessage() IUserMessage {
	if localUserMessage == nil {
		panic("implement not found for interface IUserMessage, forgot register?")
	}
	return localUserMessage
}

func RegisterUserMessage(i IUserMessage) {
	localUserMessage = i
}

func UserProductBrowse() IUserProductBrowse {
	if localUserProductBrowse == nil {
		panic("implement not found for interface IUserProductBrowse, forgot register?")
	}
	return localUserProductBrowse
}

func RegisterUserProductBrowse(i IUserProductBrowse) {
	localUserProductBrowse = i
}

func UserSearchHistory() IUserSearchHistory {
	if localUserSearchHistory == nil {
		panic("implement not found for interface IUserSearchHistory, forgot register?")
	}
	return localUserSearchHistory
}

func RegisterUserSearchHistory(i IUserSearchHistory) {
	localUserSearchHistory = i
}

func UserFavoritesItem() IUserFavoritesItem {
	if localUserFavoritesItem == nil {
		panic("implement not found for interface IUserFavoritesItem, forgot register?")
	}
	return localUserFavoritesItem
}

func RegisterUserFavoritesItem(i IUserFavoritesItem) {
	localUserFavoritesItem = i
}

func UserLevel() IUserLevel {
	if localUserLevel == nil {
		panic("implement not found for interface IUserLevel, forgot register?")
	}
	return localUserLevel
}

func RegisterUserLevel(i IUserLevel) {
	localUserLevel = i
}

func UserDistribution() IUserDistribution {
	if localUserDistribution == nil {
		panic("implement not found for interface IUserDistribution, forgot register?")
	}
	return localUserDistribution
}

func RegisterUserDistribution(i IUserDistribution) {
	localUserDistribution = i
}

func UserTagBase() IUserTagBase {
	if localUserTagBase == nil {
		panic("implement not found for interface IUserTagBase, forgot register?")
	}
	return localUserTagBase
}

func RegisterUserTagBase(i IUserTagBase) {
	localUserTagBase = i
}

func UserTagGroup() IUserTagGroup {
	if localUserTagGroup == nil {
		panic("implement not found for interface IUserTagGroup, forgot register?")
	}
	return localUserTagGroup
}

func RegisterUserTagGroup(i IUserTagGroup) {
	localUserTagGroup = i
}

func UserVoucher() IUserVoucher {
	if localUserVoucher == nil {
		panic("implement not found for interface IUserVoucher, forgot register?")
	}
	return localUserVoucher
}

func RegisterUserVoucher(i IUserVoucher) {
	localUserVoucher = i
}

func User() IUser {
	if localUser == nil {
		panic("implement not found for interface IUser, forgot register?")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}

func UserAdmin() IUserAdmin {
	if localUserAdmin == nil {
		panic("implement not found for interface IUserAdmin, forgot register?")
	}
	return localUserAdmin
}

func RegisterUserAdmin(i IUserAdmin) {
	localUserAdmin = i
}

func UserInfo() IUserInfo {
	if localUserInfo == nil {
		panic("implement not found for interface IUserInfo, forgot register?")
	}
	return localUserInfo
}

func RegisterUserInfo(i IUserInfo) {
	localUserInfo = i
}
func UserBase() IUserBase {
	if localUserBase == nil {
		panic("implement not found for interface IUserBase, forgot register?")
	}
	return localUserBase
}

func RegisterUserBase(i IUserBase) {
	localUserBase = i
}

func UserBindConnect() IUserBindConnect {
	if localUserBindConnect == nil {
		panic("implement not found for interface IUserBindConnect, forgot register?")
	}
	return localUserBindConnect
}

func RegisterUserBindConnect(i IUserBindConnect) {
	localUserBindConnect = i
}

func UserRoleCompany() IUserRoleCompany {
	if localUserRoleCompany == nil {
		panic("implement not found for interface IUserRoleCompany, forgot register?")
	}
	return localUserRoleCompany
}

func RegisterUserRoleCompany(i IUserRoleCompany) {
	localUserRoleCompany = i
}
