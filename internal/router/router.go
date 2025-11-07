package router

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"yinglianai.com/internal/controller/account"
	"yinglianai.com/internal/controller/analytics"
	"yinglianai.com/internal/controller/content"
	"yinglianai.com/internal/controller/pay"
	"yinglianai.com/internal/controller/pt"
	"yinglianai.com/internal/controller/shop"
	"yinglianai.com/internal/controller/shop/buyer"
	"yinglianai.com/internal/controller/shop/supplier"
	"yinglianai.com/internal/controller/stock"
	"yinglianai.com/internal/controller/sys"
	ocr2 "yinglianai.com/internal/controller/sys/ocr"
	"yinglianai.com/internal/controller/trade"
	"yinglianai.com/internal/service"
)

type routeFunc func(s *ghttp.Server)

var binds []routeFunc

func registerRoute(r routeFunc) {
	binds = append(binds, r)
}

// InitRouter 绑定路由
func InitRouter(s *ghttp.Server) {
	//需要传播给异步流程或者保持和之前逻辑兼容
	s.Use(service.Middleware().NeverDoneCtx)

	s.Use(service.Middleware().MiddlewareErrorHandler)
	s.Use(service.Middleware().MiddlewareHandlerResponse)
	s.Use(service.Middleware().StripUnsafeHeaders(gctx.New()))

	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(service.MiddlewareIpLimiter().Limit(gctx.New()))

		group.Middleware(service.Middleware().Ctx)
		group.Middleware(service.Middleware().Auth(gctx.New()))

		//钩子记录异步日志
		//group.Hook("/manage/*", ghttp.HookAfterOutput, service.LogAction().OperateLog)
		//group.Hook("/front/*", ghttp.HookAfterOutput, service.AccessHistory().OperateAccess)

		group.Group("/s/v1", registerSeller)

		group.Group("/b/v1", registerBuyer)

		group.Group("/y/v1", registerAdmin)

	})

	for _, bind := range binds {
		bind(s)
	}
}

// registerAdmin 注册总后台（颖链）路由
func registerAdmin(group *ghttp.RouterGroup) {
	group.Bind(
		account.AdminUser,
		account.YlUserInfo,
		account.YlEmployee,
		account.YlRole,

		pt.YlProductCategory,
		pt.YlProductAssist,
		pt.YlProductComment,
		pt.YlProductBrand,
		pt.YlProductTag,
		pay.AdminStoreWithdrawal,
		pay.AdminConsumeRecord,

		shop.YFeeApply,
		shop.YFee,
		shop.YShop,
		shop.AdminYopMerchant,

		sys.YlConfig,
		sys.YlMaterial,
		sys.YlUpload,
		sys.ExpressBase,

		supplier.YlSupplierManage,
		supplier.YlSupplierAccount,
		//supplier.YlSupplierBase,
		//supplier.YlSupplierInfo,
		buyer.YlBuyerManage,
		buyer.YlBuyerAccount,
		//buyer.YlBuyerBase,
		//buyer.YlBuyerInfo,
		content.YlContentManage,
		account.YlSellerRegister,
		account.YlBuyerRegister,
		account.YlAdminLogin,
		analytics.YLAnalytics,
	)
}

// registerBuyer 注册买方（采购商）路由
func registerBuyer(group *ghttp.RouterGroup) {
	group.Middleware(service.Middleware().BindShareCode)
	group.Bind(
		account.BuyerLogin,
		account.BuyerStore,
		account.BuyerRole,
		account.BuyerEmployee,
		account.BuyerUser,
		account.BuyerRegister,

		pt.BuyerProduct,
		pt.BuyerProductComment,

		shop.BuyerShop,
		shop.BuyerFavoritesItem,
		shop.BuyerFavoritesSeller,
		shop.BuyerFavoritesBuyer,
		shop.BuyerFavoritesProduct,
		shop.BuyerUserProductBrowse,
		shop.BuyerCart,
		shop.BuyerCartTpl,
		shop.BuyerCartTplItem,
		shop.BuyerInvoice,
		shop.BuyerUserVoucher,
		shop.BuyerDeliveryAddress,
		shop.BuyerCustomer,
		shop.BuyerCustomerApply,
		shop.BuyerEntry,

		trade.BuyerOrder,
		trade.BuyerOrderInvoice,
		trade.BuyerOrderMessage,
		//trade.BuyerCart,
		//trade.BuyerReturn,
		trade.BuyerOrderReturn,
		trade.BuyerOrderReturnReaso,
		trade.BuyerWalletOrder,
		pay.PaymentIndex,
		pay.BuyerWallet,
		pay.BuyerPayPwd,
		pay.BuyerRecord,

		analytics.BuyerProductComment,
		analytics.BuyerOrder,

		shop.BuyerShareCode,

		sys.BuyerUpload,
		sys.BuyerDistrict,
		pay.BuyerPaymentCallback,
	)
}

// registerSeller 注册卖方（供应商）路由
func registerSeller(group *ghttp.RouterGroup) {
	group.Bind(
		account.SellerLogin,
		account.SellerStore,
		account.SellerRole,
		account.SellerEmployee,
		account.SellerEmployeeScope,
		account.SellerUser,
		account.SellerRegister,
		account.SellerShippingAddress,

		pt.SellerProduct,
		pt.SellerProductAttr,
		pt.SellerPtGroup,
		pt.SellerProductSpec,
		pt.SellerProductSpecItem,
		pt.SellerProductUnit,
		pt.SellerProductTag,

		stock.SellerStock,
		stock.SellerStockTransfer,
		stock.SellerPurchase,
		stock.SellerStocktaking,
		stock.SellerStockAlarm,

		shop.SellerExpressLogistics,
		shop.SellerShippingAddress,
		shop.SellerTransportType,
		shop.SellerTransportItem,
		shop.SellerVoucher,
		shop.SellerCustomer,
		shop.SellerCustomerApply,
		shop.SellerCustomerEmployee,
		shop.SellerProtocolPrice,
		shop.SellerMemberPrice,
		shop.SellerTag,
		shop.SellerShop,
		shop.SellerEntry,
		shop.SellerStoreSetup,
		shop.SellerStoreConfig,
		shop.SellerCustomerAddress,
		shop.SellerStoreReport,
		shop.SellerFee,

		pay.SellerRecord,
		pay.SellerStoreBanks,
		pay.SellerStoreWithdrawal,
		pay.SellerPaymentIndex,
		pay.SellerPayChannels,
		trade.SellerOrder,
		trade.SellerOrderRemark,
		trade.SellerOrderInvoice,
		trade.SellerOrderLogistics,
		trade.SellerOrderStock,
		trade.SellerOrderReturn,
		trade.SellerOrderReturnReaso,
		trade.SellerPickReturn,
		analytics.SellerTradeUser,
		analytics.SellerTradeOrder,
		analytics.SellerProductComment,
		analytics.SellerStat,

		shop.SellerShareCode,
		stock.SellerWarehouse,
		stock.SellerSupplier,

		sys.SellerUpload,
		sys.SellerDistrict,
		ocr2.SellerOcr,
	)
}
