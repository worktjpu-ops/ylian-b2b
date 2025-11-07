package service

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/yeepay"
)

type (
	ISellerOrder interface {
		// GetDetail 供应商订单详情
		GetDetail(ctx context.Context, in *model.SellerOrderDetailInput) (detail *model.SellerOrderDetailVo, err error)
		// GetDetailSku 供应商订单详情
		GetDetailSku(ctx context.Context, in *model.SellerOrderDetailSkuInput) ([]*model.SellerOrderDetailItemVo, error)
		// GetList 供应商订单列表
		GetList(ctx context.Context, in *model.SellerOrderListInput) (out *model.SellerOrderListOutput, err error)

		// ExportList 订单列表导出
		ExportList(ctx context.Context, in *model.SellerOrderListInput) error
		// ExportSkuList 订单商品详情导出
		ExportSkuList(ctx context.Context, in *model.SellerOrderListInput) error
		// ExportSkuPickList 订单商品出库导出
		ExportSkuPickList(ctx context.Context, in *model.SellerOrderListInput) error

		// GetConsumeTrade 订单商品出库导出
		GetConsumeTrade(ctx context.Context, orderId string) (*model.OrderConsumeTradeOutput, error)
	}
	IDistributionOrderItem interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.DistributionOrderItemListInput) (out []*entity.DistributionOrderItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.DistributionOrderItemListInput) (out *do.DistributionOrderItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.DistributionOrderItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.DistributionOrderItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		SettleDistributionUserOrder(ctx context.Context, orderId string) (flag bool, err error)
	}
	IOrderData interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderData, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderData, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderDataListInput) (out []*entity.OrderData, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderDataListInput) (out *do.OrderDataListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderData) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderData) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IOrderLogistics interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderLogistics, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderLogistics, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderLogisticsListInput) (out []*entity.OrderLogistics, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderLogisticsListInput) (out *do.OrderLogisticsListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *model.OrderLogisticAddInput) error
		// Shipping 编辑
		Shipping(ctx context.Context, in *model.OrderLogisticShippingInput) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetSkuLogisticsItemMp 获取订单出货单商品信息
		GetSkuLogisticsItemMp(ctx context.Context, orderItemIds []uint64) (map[uint64][]*entity.OrderLogisticsItem, error)
		// GetList 分页读取
		GetList(ctx context.Context, in *model.LogisticListInput) (out []*model.LogisticListOutput, err error)
		// GetDetail 获取详情
		GetDetail(ctx context.Context, in *model.LogisticListInput) (out *model.LogisticListOutput, err error)
		// GetShippingAddressBySku 获取物流发货地址
		GetShippingAddressBySku(ctx context.Context, orderItemIds []int64) ([]*model.LogisticsAddress, error)
	}
	IOrderReturn interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderReturn, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderReturn, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderReturnListInput) (out []*entity.OrderReturn, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderReturnListInput) (out *do.OrderReturnListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderReturn) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderReturn) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetByReturnId 根据退货 ID 获取订单退货信息
		GetByReturnId(ctx context.Context, returnId string) (*model.OrderReturnVo, error)
		// Refused 拒绝退货退款
		Refused(ctx context.Context, orderReturn *do.OrderReturn) (bool, error)
		// Review 审核退货退款
		Review(ctx context.Context, orderReturn *do.OrderReturn, receivingAddress uint) (bool, error)
		// GetList 获取订单退货列表
		GetList(ctx context.Context, input *do.OrderReturnListInput) (res *model.OrderReturnOutput, err error)
		GetReturn(ctx context.Context, returnId any) (*model.OrderReturnVo, error)
		// EditReturn 编辑退货
		EditReturn(ctx context.Context, orderReturn *do.OrderReturn) (bool, error)
		// Cancel 取消订单
		Cancel(ctx context.Context, returnId string, userId uint) (bool, error)
		// ReturnItem 读取订单退货详情
		ReturnItem(ctx context.Context, orderId string, orderItemId string, userId uint) (*model.OrderReturnItemVo, error)
		// AddItem 添加订单退货
		AddItem(ctx context.Context, orderReturnInput *model.OrderReturnInput) (returnId string, err error)
		AddReturnByItem(ctx context.Context, orderReturn *do.OrderReturn, returnItems []*do.OrderReturnItem) (bool, error)
		//新业务逻辑
		//AddItemsPreCheck 添加订单售后预检查
		AddItemsPreCheck(ctx context.Context, in *model.BuyerOrderReturnInput) (check bool, err error)
		//AddItems 添加订单售后
		AddItems(ctx context.Context, in *model.BuyerOrderReturnInput) (returnId string, err error)
		//CalcItemsReturnAmount 计算退款额度
		CalcItemsReturnAmount(ctx context.Context, in *model.BuyerOrderReturnInput) (out *model.BuyerOrderReturnInput, err error)
		//AddFullItems 添加订单售后(全额退款)
		AddFullItems(ctx context.Context, in *model.BuyerOrderReturnInput) (returnId string, err error)
		// GetAllReturn 订单的所有售后退款
		GetAllReturn(ctx context.Context, in *model.BuyerOrderReturnListInput) (out *model.BuyerOrderReturnListOutput, err error)
	}
	ISellerOrderReturn interface {
		// GetList 售后维权列表
		GetList(ctx context.Context, in *model.SellerReturnListInput) (*model.SellerReturnListOutput, error)
		// GetDetail 售后维权详情
		GetDetail(ctx context.Context, storeId uint, returnId string) (*model.SellerReturnDetail, error)
		// CheckOrderIsAllReturn 检查订单是否全部退货
		CheckOrderIsAllReturn(ctx context.Context, orderId string) error
		// EditState 编辑退货状态
		EditState(ctx context.Context, in *model.SellerReturnAuditInput) error
		// GetAuditLog 审核日志
		GetAuditLog(ctx context.Context, storeId uint, returnId string) (*model.SellerReturnAuditLog, error)
		// DealOrderReturnRefundNotify 处理易宝退款通知
		DealOrderReturnRefundNotify(ctx context.Context, in *yeepay.RefundResultNotify) error
	}
	IOrderReturnItem interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderReturnItem, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderReturnItem, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderReturnItemListInput) (out []*entity.OrderReturnItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderReturnItemListInput) (out *do.OrderReturnItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderReturnItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderReturnItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IOrderStateLog interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderStateLog, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderStateLog, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderStateLogListInput) (out []*entity.OrderStateLog, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderStateLogListInput) (out *do.OrderStateLogListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderStateLog) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderStateLog) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IUserCart interface {
		// List 分页读取
		GetList(ctx context.Context, in *do.UserCartListInput) (out *model.CheckoutOutput, err error)
		// Checkout
		/**
		 * 生成订单数据，结算checkout预览及生成订单, 理论上属于订单模块
		 * <p>
		 * 1、购物车中商品基本信息读取
		 * 2、格式化数据（阶梯价计算等等），店铺数据分组，商品仓库分组
		 * 3、活动数据、优惠折扣团购等等
		 * 4、活动商品数据满赠满减、加价购、换购等等
		 * 5、根据选择，计算订单信息，将上一步权限验证并将结果计入数据中, 店铺商品总价 = 加价购商品总价 + 购物车非活动商品总价（按照限时折扣和团购价计算）
		 * 6、
		 * 7、结算使用部分
		 * 7.1、可用店铺优惠券、店铺礼品卡、店铺红包
		 * 7.2、可用平台红包、平台优惠券、礼品卡
		 * 7.3、最终折扣计算(最终支付价格打折)
		 * 7.4、计算每样商品的佣金
		 * 7.5、计算最终运费，运费根据重量计费，同一店铺一次发货，商品独立计算快递费用不合理。
		 * 9、计算总价
		 *
		 * @param in
		 * @return
		 */
		Checkout(ctx context.Context, in *model.CheckoutInput) (out *model.CheckoutOutput, err error)
		/**
		 * formatCartRows 生成订单数据，结算checkout预览及生成订单
		 * 1、购物车中商品基本信息读取
		 * 2、店铺数据分组，商品仓库分组
		 * 3、活动数据、优惠折扣、团购、（阶梯价计算）等等
		 * 4、活动商品数据满赠、兑换等等
		 * 5、根据选择，计算订单信息，将上一步权限验证并将结果计入数据中, 店铺商品总价 = 加价购商品总价 + 购物车非活动商品总价（按照限时折扣和团购价计算）
		 * 6、
		 *
		 * @param in 购物车数据
		 */
		FormatCartRows(ctx context.Context, in *model.CheckoutInput) (out *model.CheckoutOutput, err error)
		CalTransportFreight(ctx context.Context, storeItemVo *model.StoreItemForOrderVo, districtId uint) (out float64, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserCartListInput) (out *do.UserCartListOutput, err error)
		// AddCart 新增
		AddCart(ctx context.Context, in *model.CartAddInput) (res bool, err error)
		// Sel 选中状态
		Sel(ctx context.Context, input *model.UserCartSelectInput) (res bool, err error)
		// EditQuantity 编辑数量
		EditQuantity(ctx context.Context, userCart *do.UserCart, userId uint) (affected int64, err error)
		// Edit 编辑数量
		Edit(ctx context.Context, in *do.UserCart) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Add 编辑数量
		Add(ctx context.Context, in *do.UserCart) (affected int64, err error)
	}
	IOrder interface {
		// GetDetailForBuyer 读取订单
		GetDetailForBuyer(ctx context.Context, orderId string) (detail *model.BuyerOrderDetailVo, err error)
		// GetListForBuyer 订单搜索查询列表
		GetListForBuyer(ctx context.Context, in *model.BuyerOrderListInput) (out *model.BuyerOrderListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddOutput, err error)
		// Edit 新增
		Edit(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddOutput, err error)
		// Preview 预览
		Preview(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddOutput, err error)
		// Cancel 取消订单
		Cancel(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error)
		// ReturnCancel 取消订单（专门适用于退款场景，并且属于全部或全额退款）
		ReturnCancel(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error)
		// DoCancel 取消订单
		DoCancel(ctx context.Context, orderId string, orderStateNote string) error
		// SetPaidYes 支付完成
		SetPaidYes(ctx context.Context, orderId string) (flag bool, err error)
		// SetOnlyPaidYes 支付完成,只修改支付状态，不修改订单状态
		SetOnlyPaidYes(ctx context.Context, orderId string, paymentTime *gtime.Time) (flag bool, err error)
		// Review 审核订单
		Review(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error)
		// Finance 财务审核
		Finance(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error)
		// Picking 出库审核
		Picking(ctx context.Context, in *model.OrderPickingInput) error
		// CheckOrderReturnWaiting 判断是否有待审核售后订单条件限制
		CheckOrderReturnWaiting(ctx context.Context, orderId string) (flag bool, err error)
		// Shipping 发货
		Shipping(ctx context.Context, in *model.OrderShippingInput) error
		// Receive 收货
		Receive(ctx context.Context, in *model.OrderReceiveInput) (flag bool, err error)
		// StateReBack 状态退回
		StateReBack(ctx context.Context, in *model.OrderStatReBackInput) error
		// EditNextState 修改订单为下一个待处理状态
		EditNextState(ctx context.Context, orderId string, orderStateId uint, nextOrderStateId uint, orderStateNote string) (flag bool, err error)

		CancelActivity(ctx context.Context, orderId string) (flag bool, err error)
		// IfActivity 判断是否有活动条件限制
		IfActivity(ctx context.Context, orderId string) bool
		// GetOrderStatisticsInfo 根据用户id获取用户订单统计信息
		GetOrderStatisticsInfo(ctx context.Context, userId uint) (*model.OrderNumOutput, error)
		// GetOrderNum 订单数量
		GetOrderNum(ctx context.Context, in *model.OrderNumInput) int64
		BuyerAccountsPayableList(ctx context.Context, in *model.BuyerAccountsPayableListInput) (out *model.BuyerAccountsPayableListOutput, err error)
		// DoReleaseItemFrozenStock 商品Item级别的SKU 库存释放，仅用于退款场景下的部分商品依次释放库存
		DoReleaseItemFrozenStock(ctx context.Context, orderItemId uint64) error
	}
	IOrderBase interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderBase, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderBase, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderBaseListInput) (out []*entity.OrderBase, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderBaseListInput) (out *do.OrderBaseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderBase) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderBase) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// IsOrderReturnable 判断订单是否具备可退款的基础条件
		IsOrderReturnable(ctx context.Context, in *model.BuyerOrderReturnInput) (out *entity.OrderBase, err error)
	}
	IOrderInfo interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderInfo, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderInfo, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderInfoListInput) (out []*entity.OrderInfo, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderInfoListInput) (out *do.OrderInfoListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderInfo) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderInfo) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// IfCancel 是否可以取消
		IfCancel(ctx context.Context, orderStateId uint) bool
		// IfReturn 是否可以发货
		IfReturn(ctx context.Context, orderStateId, orderIsPaid uint) bool
		// IfShipping 是否可以退货
		IfShipping(ctx context.Context, orderStateId uint) bool
		// GetNextOrderStateId 读取订单状态流程配置
		GetNextOrderStateId(ctx context.Context, order *entity.OrderInfo) (uint, error)
		// GetPreOrderStateId 读取订单状态流程配置
		GetPreOrderStateId(ctx context.Context, info *entity.OrderInfo) (uint, error)
		// GetOrderStateProcess 读取订单状态流程配置
		GetOrderStateProcess(ctx context.Context, storeId uint) ([]uint, error)
	}
	IOrderItem interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderItem, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderItem, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderItemListInput) (out []*entity.OrderItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderItemListInput) (out *do.OrderItemListOutput, err error)
		// FindForBuyerVo 查找买家视图
		FindForBuyerVo(ctx context.Context, in *do.OrderItemListInput) (out []*model.BuyerOrderItemVo, err error)
		// FindForSellerVo 保存
		FindForSellerVo(ctx context.Context, in *model.SellerOrderItemInput) ([]*model.SellerOrderItemVo, error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Save 保存
		Save(ctx context.Context, in *do.OrderItem) (affected int64, err error)
		// Saves 保存
		Saves(ctx context.Context, in []*do.OrderItem) (affected int64, err error)

		// GetSkuUnitRate 获取商品单位转化关系
		GetSkuUnitRate(ctx context.Context, orderItemId uint64, unitId int64) (float64, error)
		GetSkuUnit(ctx context.Context, orderItemId uint64, unitId int64) (*entity.ProductItemUnit, *entity.ProductItemUnit, error)
		// MakeItemInfo 创建Item与info的对应关系
		MakeItemInfo(ctx context.Context, orderId string) ([]*entity.OrderItemInfo, error)
	}
	IOrderItemInfo interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderItemInfo, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderItemInfo, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderItemInfoListInput) (out []*entity.OrderItemInfo, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderItemInfoListInput) (out *do.OrderItemInfoListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderItemInfo) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderItemInfo) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Save 保存
		Save(ctx context.Context, in *do.OrderItemInfo) (affected int64, err error)
		// Saves 保存
		Saves(ctx context.Context, in []*do.OrderItemInfo) (affected int64, err error)
		// GetOrderItemInfoVo 获取
		GetOrderItemInfoVo(ctx context.Context, orderItemIds []uint64) (map[uint64]*model.OrderItemInfoVo, error)
	}
	IDistributionOrder interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.DistributionOrderListInput) (out []*entity.DistributionOrder, err error)
		// List 分页读取
		List(ctx context.Context, in *do.DistributionOrderListInput) (out *do.DistributionOrderListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.DistributionOrder) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.DistributionOrder) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// InitDistributionUserOrder 删除多条记录模式
		InitDistributionUserOrder(ctx context.Context, distributionOrderVo *model.DistributionOrderVo, itemRows []*do.OrderItem) (distFlag bool, err error)
		SettleDistributionUserOrder(ctx context.Context, orderId string) (distFlag bool, err error)
	}

	IChainCode interface {
		// Get 读取兑换码
		Get(ctx context.Context, id any) (out *entity.ChainCode, err error)
		// Gets 读取多条兑换码
		Gets(ctx context.Context, id any) (list []*entity.ChainCode, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ChainCodeListInput) (out []*entity.ChainCode, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ChainCodeListInput) (out *do.ChainCodeListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ChainCode) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ChainCode) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IOrderDeliveryAddress interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderDeliveryAddress, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderDeliveryAddress, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderDeliveryAddressListInput) (out []*entity.OrderDeliveryAddress, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderDeliveryAddressListInput) (out *do.OrderDeliveryAddressListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderDeliveryAddress) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderDeliveryAddress) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Save 报错
		Save(ctx context.Context, in *do.OrderDeliveryAddress) (affected int64, err error)
	}
	IOrderInvoice interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderInvoiceListInput) (out []*entity.OrderInvoice, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderInvoiceListInput) (out *do.OrderInvoiceListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderInvoice) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderInvoice) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Remove 删除多条记录模式
		RemoveWhere(ctx context.Context, where *do.OrderInvoiceListInput) (affected int64, err error)
	}
	IOrderReturnReason interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderReturnReasonListInput) (out []*entity.OrderReturnReason, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderReturnReasonListInput) (out *do.OrderReturnReasonListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderReturnReason) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderReturnReason) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IWalletOrder interface {
		// List 分页读取
		List(ctx context.Context, in *model.WalletOrderListInput) (out *model.WalletOrderListOutput, err error)
		// Detail 详情
		Detail(ctx context.Context, in *model.WalletOrderDetailInput) (out *model.WalletOrderDetailOutput, err error)
	}
	ILogisticsMapSub interface {
		// Get 读取订单
		Get(ctx context.Context, logisticId string) (out *entity.LogisticsMapSub, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, logisticId string) (list []*entity.LogisticsMapSub, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.LogisticsMapSubListInput) (out []*entity.LogisticsMapSub, err error)
		// List 分页读取
		List(ctx context.Context, in *do.LogisticsMapSubListInput) (out *do.LogisticsMapSubListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.LogisticsMapSub) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.LogisticsMapSub) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	ILogisticsMapPoll interface {
		// Get 读取订单
		Get(ctx context.Context, logisticId string) (out *entity.LogisticsMapPoll, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, logisticId string) (list []*entity.LogisticsMapPoll, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.LogisticsMapPollListInput) (out []*entity.LogisticsMapPoll, err error)
		// List 分页读取
		List(ctx context.Context, in *do.LogisticsMapPollListInput) (out *do.LogisticsMapPollListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.LogisticsMapPoll) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.LogisticsMapPoll) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	ILogisticsTrack interface {
		// Get 物流追踪
		Get(ctx context.Context, logisticId string) (*model.LogisticsTrackOutput, error)
		// SynQueryMap 地图轨迹查询
		SynQueryMap(ctx context.Context, logisticId string) (*model.Kd100MapTrackResp, *model.Kd100RespMsg, error)
		// SubscribeMap 地图轨迹订阅
		SubscribeMap(ctx context.Context, logisticId string) error
		// PollMap 地图轨迹推送
		PollMap(ctx context.Context, in *model.Kd100MapPollReq) *model.Kd100RespMsg
	}
	IOrderNote interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.OrderNote, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.OrderNote, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.OrderNoteListInput) (out []*entity.OrderNote, err error)
		// List 分页读取
		List(ctx context.Context, in *do.OrderNoteListInput) (out *do.OrderNoteListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.OrderNote) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OrderNote) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, in *do.OrderNoteListInput) (affected int64, err error)
		// GetRemarkList 获取订单备注列表
		GetRemarkList(ctx context.Context, in *model.OrderRemarkListInput) (*model.OrderRemarkListOutput, error)
	}
	IPickReturn interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.PickReturn, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.PickReturn, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.PickReturnListInput) (out []*entity.PickReturn, err error)
		// List 分页读取
		List(ctx context.Context, in *do.PickReturnListInput) (out *do.PickReturnListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *model.PickReturnAddInput) (string, error)
		// Edit 编辑
		Edit(ctx context.Context, in *model.PickReturnAddInput) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Audit 审核
		Audit(ctx context.Context, id any, state model.PkRnStateEnum, reason string) error
		// Reback 回退
		Reback(ctx context.Context, id string, reason string) error
		// StockReturn 退库
		StockReturn(ctx context.Context, id string, WarehouseId uint) error
		// PayReturn 退款
		PayReturn(ctx context.Context, in *model.PickReturnPayInput) error
		// GetList 获取订单备注列表
		GetList(ctx context.Context, in *model.PickReturnListInput) (*model.PickReturnListOutput, error)
		// GetDetail 获取详情
		GetDetail(ctx context.Context, id string) (*model.PickReturnDetail, error)
	}
)

var (
	localSellerOrder           ISellerOrder
	localOrder                 IOrder
	localOrderBase             IOrderBase
	localOrderInfo             IOrderInfo
	localOrderLogistics        IOrderLogistics
	localOrderReturn           IOrderReturn
	localSellerOrderReturn     ISellerOrderReturn
	localOrderReturnItem       IOrderReturnItem
	localOrderStateLog         IOrderStateLog
	localUserCart              IUserCart
	localDistributionOrder     IDistributionOrder
	localChainCode             IChainCode
	localOrderDeliveryAddress  IOrderDeliveryAddress
	localOrderInvoice          IOrderInvoice
	localOrderItem             IOrderItem
	localOrderItemInfo         IOrderItemInfo
	localDistributionOrderItem IDistributionOrderItem
	localOrderData             IOrderData
	localOrderReturnReason     IOrderReturnReason
	localLogisticsTrack        ILogisticsTrack
	localLogisticsMapSub       ILogisticsMapSub
	localLogisticsMapPoll      ILogisticsMapPoll
	localOrderNote             IOrderNote
	localPickReturn            IPickReturn
	localWalletOrder           IWalletOrder
)

func SellerOrder() ISellerOrder {
	if localSellerOrder == nil {
		panic("implement not found for interface ISellerOrder, forgot register?")
	}
	return localSellerOrder
}

func RegisterSellerOrder(i ISellerOrder) {
	localSellerOrder = i
}

func DistributionOrder() IDistributionOrder {
	if localDistributionOrder == nil {
		panic("implement not found for interface IDistributionOrder, forgot register?")
	}
	return localDistributionOrder
}

func RegisterDistributionOrder(i IDistributionOrder) {
	localDistributionOrder = i
}

func ChainCode() IChainCode {
	if localChainCode == nil {
		panic("implement not found for interface IChainCode, forgot register?")
	}
	return localChainCode
}

func RegisterChainCode(i IChainCode) {
	localChainCode = i
}

func OrderDeliveryAddress() IOrderDeliveryAddress {
	if localOrderDeliveryAddress == nil {
		panic("implement not found for interface IOrderDeliveryAddress, forgot register?")
	}
	return localOrderDeliveryAddress
}

func RegisterOrderDeliveryAddress(i IOrderDeliveryAddress) {
	localOrderDeliveryAddress = i
}

func OrderInvoice() IOrderInvoice {
	if localOrderInvoice == nil {
		panic("implement not found for interface IOrderInvoice, forgot register?")
	}
	return localOrderInvoice
}

func RegisterOrderInvoice(i IOrderInvoice) {
	localOrderInvoice = i
}

func OrderItem() IOrderItem {
	if localOrderItem == nil {
		panic("implement not found for interface IOrderItem, forgot register?")
	}
	return localOrderItem
}

func RegisterOrderItem(i IOrderItem) {
	localOrderItem = i
}

func OrderItemInfo() IOrderItemInfo {
	if localOrderItemInfo == nil {
		panic("implement not found for interface IOrderItemInfo, forgot register?")
	}
	return localOrderItemInfo
}

func RegisterOrderItemInfo(i IOrderItemInfo) {
	localOrderItemInfo = i
}

func DistributionOrderItem() IDistributionOrderItem {
	if localDistributionOrderItem == nil {
		panic("implement not found for interface IDistributionOrderItem, forgot register?")
	}
	return localDistributionOrderItem
}

func RegisterDistributionOrderItem(i IDistributionOrderItem) {
	localDistributionOrderItem = i
}

func OrderData() IOrderData {
	if localOrderData == nil {
		panic("implement not found for interface IOrderData, forgot register?")
	}
	return localOrderData
}

func RegisterOrderData(i IOrderData) {
	localOrderData = i
}

func UserCart() IUserCart {
	if localUserCart == nil {
		panic("implement not found for interface IUserCart, forgot register?")
	}
	return localUserCart
}

func RegisterUserCart(i IUserCart) {
	localUserCart = i
}

func Order() IOrder {
	if localOrder == nil {
		panic("implement not found for interface IOrder, forgot register?")
	}
	return localOrder
}

func RegisterOrder(i IOrder) {
	localOrder = i
}

func OrderBase() IOrderBase {
	if localOrderBase == nil {
		panic("implement not found for interface IOrderBase, forgot register?")
	}
	return localOrderBase
}

func RegisterOrderBase(i IOrderBase) {
	localOrderBase = i
}

func OrderInfo() IOrderInfo {
	if localOrderInfo == nil {
		panic("implement not found for interface IOrderInfo, forgot register?")
	}
	return localOrderInfo
}

func RegisterOrderInfo(i IOrderInfo) {
	localOrderInfo = i
}

func OrderLogistics() IOrderLogistics {
	if localOrderLogistics == nil {
		panic("implement not found for interface IOrderLogistics, forgot register?")
	}
	return localOrderLogistics
}

func RegisterOrderLogistics(i IOrderLogistics) {
	localOrderLogistics = i
}

func LogisticsTrack() ILogisticsTrack {
	if localLogisticsTrack == nil {
		panic("implement not found for interface ILogisticsTrack, forgot register?")
	}
	return localLogisticsTrack
}

func RegisterLogisticsTrack(i ILogisticsTrack) {
	localLogisticsTrack = i
}

func LogisticsMapSub() ILogisticsMapSub {
	if localLogisticsMapSub == nil {
		panic("implement not found for interface ILogisticsMapSub, forgot register?")
	}
	return localLogisticsMapSub
}

func RegisterLogisticsMapSub(i ILogisticsMapSub) {
	localLogisticsMapSub = i
}

func LogisticsMapPoll() ILogisticsMapPoll {
	if localLogisticsMapPoll == nil {
		panic("implement not found for interface ILogisticsMapPoll, forgot register?")
	}
	return localLogisticsMapPoll
}

func RegisterLogisticsMapPoll(i ILogisticsMapPoll) {
	localLogisticsMapPoll = i
}
func OrderReturn() IOrderReturn {
	if localOrderReturn == nil {
		panic("implement not found for interface IOrderReturn, forgot register?")
	}
	return localOrderReturn
}

func RegisterOrderReturn(i IOrderReturn) {
	localOrderReturn = i
}

func SellerOrderReturn() ISellerOrderReturn {
	if localSellerOrderReturn == nil {
		panic("implement not found for interface ISellerOrderReturn, forgot register?")
	}
	return localSellerOrderReturn
}

func RegisterSellerOrderReturn(i ISellerOrderReturn) {
	localSellerOrderReturn = i
}

func OrderReturnItem() IOrderReturnItem {
	if localOrderReturnItem == nil {
		panic("implement not found for interface IOrderReturnItem, forgot register?")
	}
	return localOrderReturnItem
}

func RegisterOrderReturnItem(i IOrderReturnItem) {
	localOrderReturnItem = i
}

func OrderStateLog() IOrderStateLog {
	if localOrderStateLog == nil {
		panic("implement not found for interface IOrderStateLog, forgot register?")
	}
	return localOrderStateLog
}

func RegisterOrderStateLog(i IOrderStateLog) {
	localOrderStateLog = i
}
func OrderReturnReason() IOrderReturnReason {
	if localOrderReturnReason == nil {
		panic("implement not found for interface IOrderReturnReason, forgot register?")
	}
	return localOrderReturnReason
}

func RegisterOrderReturnReason(i IOrderReturnReason) {
	localOrderReturnReason = i
}

func WalletOrder() IWalletOrder {
	if localWalletOrder == nil {
		panic("implement not found for interface IWalletOrder, forgot register?")
	}
	return localWalletOrder
}

func RegisterWalletOrder(i IWalletOrder) {
	localWalletOrder = i
}

func OrderNote() IOrderNote {
	if localOrderNote == nil {
		panic("implement not found for interface IOrderNote, forgot register?")
	}
	return localOrderNote
}

func RegisterOrderNote(i IOrderNote) {
	localOrderNote = i
}

func PickReturn() IPickReturn {
	if localPickReturn == nil {
		panic("implement not found for interface IPickReturn, forgot register?")
	}
	return localPickReturn
}

func RegisterPickReturn(i IPickReturn) {
	localPickReturn = i
}
