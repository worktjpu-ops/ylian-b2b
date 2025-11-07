package product

import (
	"context"
	"fmt"
	"math"
	"yinglianai.com/utility/array"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sProductItem struct{}

func init() {
	service.RegisterProductItem(NewProductItem())
}

func NewProductItem() *sProductItem {
	return &sProductItem{}
}

// dealItems 处理ProductItem
func (s *sProductItem) dealItems(ctx context.Context, list []*entity.ProductItem) error {
	for i := range list {
		//兼容开源版
		list[i].AvailableQuantity = list[i].ItemQuantity - list[i].ItemQuantityFrozen
		// 设置销售价
		list[i].ItemSalePrice = list[i].ItemUnitPrice
	}
	return nil
}

// Get 读取SKU
func (s *sProductItem) Get(ctx context.Context, id any) (out *entity.ProductItem, err error) {
	var list []*entity.ProductItem
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条SKU
func (s *sProductItem) Gets(ctx context.Context, id any) (list []*entity.ProductItem, err error) {
	list, err = dao.ProductItem.Gets(ctx, id)

	if err != nil || len(list) == 0 {
		return list, err
	}
	if errDeal := s.dealItems(ctx, list); errDeal != nil {
		return list, errDeal
	}

	return list, nil
}

// Find 查询数据
func (s *sProductItem) Find(ctx context.Context, in *do.ProductItemListInput) (out []*entity.ProductItem, err error) {
	out, err = dao.ProductItem.Find(ctx, in)
	if err != nil || len(out) == 0 {
		return out, err
	}
	if errDeal := s.dealItems(ctx, out); errDeal != nil {
		return out, errDeal
	}
	return out, err
}

// List 分页读取
func (s *sProductItem) List(ctx context.Context, in *do.ProductItemListInput) (out *do.ProductItemListOutput, err error) {
	out, err = dao.ProductItem.List(ctx, in)
	if err != nil || len(out.Items) == 0 {
		return out, err
	}
	if errDeal := s.dealItems(ctx, out.Items); errDeal != nil {
		return out, errDeal
	}
	return out, err
}

// Edit 编辑
func (s *sProductItem) Edit(ctx context.Context, in *do.ProductItem) (affected int64, err error) {
	_, err = dao.ProductItem.Edit(ctx, in.ItemId, in)

	if err != nil {
		return 0, err
	}
	return
}

// LockSkuStock 锁库存
func (s *sProductItem) LockSkuStock(ctx context.Context, itemId uint64, cartQuantity float64) (affected int64, err error) {
	res, err := dao.ProductItem.Ctx(ctx).WherePri(itemId).
		Increment(dao.ProductItem.Columns().ItemQuantityFrozen, cartQuantity)
	//dao.ProductItem.Increment(ctx, itemId, dao.ProductItem.Columns().ItemQuantityFrozen, cartQuantity)

	if err != nil {
		return 0, err
	}

	affected, err = res.RowsAffected()

	return
}

// ReleaseSkuStock 锁库存
func (s *sProductItem) ReleaseSkuStock(ctx context.Context, itemId uint64, releaseQuantity float64) (affected int64, err error) {
	res, err := dao.ProductItem.Ctx(ctx).WherePri(itemId).
		Decrement(dao.ProductItem.Columns().ItemQuantityFrozen, releaseQuantity)

	if err != nil {
		return 0, err
	}

	affected, err = res.RowsAffected()
	return
}

// SkuPicking sku出库
func (s *sProductItem) SkuPicking(ctx context.Context, itemId uint64, quantity float64) error {
	res, errItemQuantity := dao.ProductItem.Ctx(ctx).Where(dao.ProductItem.Columns().ItemId, itemId).
		Decrement(dao.ProductItem.Columns().ItemQuantity, quantity)
	if errItemQuantity != nil {
		return errItemQuantity
	}
	itemQuantityAffect, _ := res.RowsAffected()
	if itemQuantityAffect == 0 {
		return gerror.New("商品库存不足")
	}

	res, errItemQuantity = dao.ProductItem.Ctx(ctx).Where(dao.ProductItem.Columns().ItemId, itemId).
		Decrement(dao.ProductItem.Columns().ItemQuantityFrozen, quantity)
	if errItemQuantity != nil {
		return errItemQuantity
	}
	itemQuantityAffect, _ = res.RowsAffected()
	if itemQuantityAffect == 0 {
		return gerror.New("商品库存不足")
	}

	return nil
}

// IncreaseSkuStock sku入库
func (s *sProductItem) IncreaseSkuStock(ctx context.Context, itemId uint64, quantity float64) (affected int64, err error) {
	res, err := dao.ProductItem.Ctx(ctx).WherePri(itemId).
		Increment(dao.ProductItem.Columns().ItemQuantity, quantity)

	if err != nil {
		return 0, err
	}

	affected, err = res.RowsAffected()
	return
}

// List 分页读取
func (s *sProductItem) ListItemKey(ctx context.Context, req *pt.ItemListReq) (out *do.ItemListKeyOutput, err error) {

	var (
		orm    = dao.ProductItem.Ctx(ctx).OmitEmpty()
		rTable = dao.ProductItem.Table()
		rCls   = dao.ProductItem.Columns()
		nTable = dao.ProductIndex.Table()
		nCls   = dao.ProductIndex.Columns()
	)

	where := do.ProductItem{
		ItemEnable: req.ItemEnable,
	}

	if !g.IsEmpty(req.ItemId) {
		where.ItemId = gconv.SliceUint64(gstr.Split(req.ItemId, ","))
	}

	orm = orm.LeftJoinOnField(nTable, rCls.ProductId)
	orm = orm.WherePrefix(rTable, where)

	orm = orm.WherePrefix(nTable, do.ProductIndex{
		StoreId:        req.StoreId,
		ProductId:      req.ProductId,
		CategoryId:     req.CategoryIds,
		StoreType:      req.StoreType,
		KindId:         req.KindId,
		BrandId:        req.BrandId,
		ProductStateId: req.ProductStateId,
	})

	// Fuzzy like querying.
	if req.ProductNameIndex != "" {
		var (
			keyLike = "%" + req.ProductNameIndex + "%"
		)
		whereFormat := fmt.Sprintf(
			"(`%s`.`%s` like ?)  ",
			nTable, nCls.ProductNameIndex,
		)

		orm = orm.Where(whereFormat, keyLike)
	}

	if req.ProductName != "" {
		var (
			keyLike = "%" + req.ProductName + "%"
		)
		whereFormat := fmt.Sprintf(
			"(`%s`.`%s` like ?)  ",
			nTable, nCls.ProductName,
		)

		orm = orm.Where(whereFormat, keyLike)
	}

	orm = orm.OmitNil()

	out = &do.ItemListKeyOutput{}
	out.Page = req.Page
	out.Size = req.Size

	// 查询记录总数
	count, err1 := orm.Count()
	if err1 != nil {
		return nil, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	orm = orm.Distinct().FieldsPrefix(rTable, rCls.ItemId)

	if !g.IsEmpty(req.Sidx) && !g.IsEmpty(req.Sort) {
		orm = orm.Order(req.Sidx, req.Sort)
	}

	// Resource items..
	idRes, err := orm.Page(req.Page, req.Size).All()

	if err != nil {
		return out, err
	}

	for _, record := range idRes {
		if !record[rCls.ItemId].IsEmpty() {
			out.Items = append(out.Items, record[rCls.ItemId].Uint64())
		}
	}

	return out, nil
}

// IfOnSale 函数判断商品是否在售
func (s *sProductItem) IfOnSale(ctx context.Context, item *model.ProductItemForOrderVo) bool {
	// 计算可用库存
	// 判断是否在售
	return model.ProductStateEnum(item.ProductStateId) == consts.ProductStateNormal &&
		model.ProductStateEnum(item.ItemEnable) == consts.ProductStateNormal &&
		item.AvailableQuantity > 0 &&
		item.ItemQuantity > 0
}

//采购商视角的过滤商品SKU可见范围的方法（隐含规则：全局默认是可见的，如果设置了IN标签，则变成默认不可见；如果设置了NOT标签，则默认可见）：
//1.对于（store_id, item_id, product_id）组成的商品SKU对象
//2.查询在pt_product_release_scope表中，是否存在
//3.如果不存在，则可见（默认是可见的），返回该商品可见，结束
//4.如果存在，则按照pt_product_release_scope表中的规则返回可见性
//5.第4步存在，进一步判断可见性。存在匹配到多条规则记录，存在匹配到单条规则记录。
//6.如果匹配到单条记录，则规则较为简单，如果scope_obj是tag，则查询tag列表是否有采购商store_id，如果存在，则根据IN和NOT标签，返回可见或不可见。如果不存在且标签为IN，则返回不可见，如果不存在且标签为NOT，则返回可见。
//7.如果匹配到单条记录，则规则较为简单，如果scope_obj是store，则查询采购商store_id是否等于scope_val，如果等于，则根据IN和NOT标签，返回可见或不可见。如果不等于且标签为IN，则返回不可见，如果不等于且标签为NOT，则返回可见。
//8.如果匹配到多条规则，看似规则较为复杂，实际上还是比较简单的，因为规则不会冲突，满足即返回。这里可能存在多条IN，或者多条NOT，但不会同时匹配到IN和NOT。（需求本身，就只支持可见的选择范围，或者不可见的选择范围，不同时存在）
//9.如果多条规则，按条执行（6、7），匹配到则根据IN和NOT标签返回可见性（return）；否则持续遍历，直到遍历完所有规则
//以上过滤条件，入口在商品列表即可。 正常采购商使用路径，都是商品列表 -> 采购清单 -> 订单 -> 支付这几个流程转换。商品列表是源头，采购清单、订单、支付等可能包含历史数据，再过滤可见性不合理。
//tag列表是否有采购商store_id的判断方法：
//联表查询shop_store_tag和shop_store_customer_tag，tag_state = 10(启用中的)，才算匹配到

// DealReleaseScopeForBuyer 对批量SKU进行检查，如果不可见，则剔除并返回
func (s *sProductItem) DealReleaseScopeForBuyer(ctx context.Context, productIds []int64, buyerStoreId uint) (map[int64]bool, error) {
	// 获取商品可见范围
	scopes, err := dao.ProductReleaseScope.Find(ctx, &do.ProductReleaseScopeListInput{
		Where: do.ProductReleaseScope{ProductId: productIds},
	})
	if err != nil {
		return nil, err
	}
	scopeMp := make(map[uint64][]*entity.ProductReleaseScope)
	for _, v := range scopes {
		if _, ok := scopeMp[v.ProductId]; !ok {
			scopeMp[v.ProductId] = make([]*entity.ProductReleaseScope, 0)
		}
		scopeMp[v.ProductId] = append(scopeMp[v.ProductId], v)
	}
	// 获取客户标签
	storeIds := array.ColumnAny[*entity.ProductReleaseScope, uint](scopes, "StoreId")
	tags := make([]*entity.StoreCustomerTag, 0)
	err = dao.StoreCustomerTag.Ctx(ctx).As("ct").
		InnerJoin(dao.StoreTag.Table(), "st", "ct.tag_id = st.tag_id").
		Where("st."+dao.StoreTag.Columns().TagState, consts.TagStateEnable).
		WhereIn("ct."+dao.StoreCustomerTag.Columns().StoreId, storeIds).
		Where("ct."+dao.StoreCustomerTag.Columns().BuyerStoreId, buyerStoreId).
		Fields("ct.*").Scan(&tags)
	if err != nil {
		return nil, err
	}
	tagMp := make(map[uint][]*entity.StoreCustomerTag)
	for _, v := range tags {
		if _, ok := tagMp[v.StoreId]; !ok {
			tagMp[v.StoreId] = make([]*entity.StoreCustomerTag, 0)
		}
		tagMp[v.StoreId] = append(tagMp[v.StoreId], v)
	}
	// 过滤商品
	out := make(map[int64]bool)
	for _, productId := range productIds {
		scope, ok := scopeMp[uint64(productId)]
		if !ok || len(scope) == 0 {
			out[productId] = true
			continue
		}
		storeId := scope[0].StoreId
		if model.ScopeOptEnum(scope[0].ScopeOpt) == consts.ScopeOptIn {
			//部分可见
			for _, item := range scope {
				if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjTag {
					tagList, okTag := tagMp[storeId]
					if okTag && len(tagList) > 0 {
						for _, tag := range tagList {
							if item.ScopeVal == tag.TagId {
								out[productId] = true
							}
						}
					}
				} else if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjStore {
					if item.ScopeVal == int64(buyerStoreId) {
						out[productId] = true
					}
				}
			}
		} else if model.ScopeOptEnum(scope[0].ScopeOpt) == consts.ScopeOptNot {
			// 不给谁看
			isVisible := true
			for _, item := range scope {
				if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjTag {
					tagList, okTag := tagMp[storeId]
					if okTag && len(tagList) > 0 {
						for _, tag := range tagList {
							if item.ScopeVal == tag.TagId {
								isVisible = false
							}
						}
					}
				} else if model.ScopeObjEnum(item.ScopeObj) == consts.ScopeObjStore {
					if item.ScopeVal == int64(buyerStoreId) {
						isVisible = false
					}
				}
			}
			out[productId] = isVisible
		}
	}
	return out, nil
}

// GetNextSkuSeq 得到下一个SKU编号
func (s *sProductItem) GetNextSkuSeq(ctx context.Context) (string, error) {
	res, err := dao.ProductItem.DB().Query(ctx, "SELECT nextval('pt_number_seq') as seq")
	if err != nil {
		return "", err
	}
	return res[0]["seq"].String(), nil
}

// GetNextBarcodeSeq 得到下一个条码编号
func (s *sProductItem) GetNextBarcodeSeq(ctx context.Context) (string, error) {
	res, err := dao.ProductItem.DB().Query(ctx, "SELECT nextval('barcode_seq') as seq")
	if err != nil {
		return "", err
	}
	return res[0]["seq"].String(), nil
}

// GenPtSeq 生成商品编码
func (s *sProductItem) GenPtSeq(ctx context.Context, num int) ([]string, error) {
	out := make([]string, 0, num)
	i := 1
	for {
		if i > num {
			break
		}
		no, err := s.GetNextSkuSeq(ctx)
		if err != nil {
			return nil, err
		}
		count, errCount := dao.ProductItem.Count(ctx, &do.ProductItemListInput{
			Where: do.ProductItem{
				ItemNumber: no,
			},
		})
		if errCount != nil {
			return nil, errCount
		}
		if count > 0 {
			continue
		}
		out = append(out, no)
		i++
	}
	return out, nil
}

// CheckPtSeq 检查商品编码
func (s *sProductItem) CheckPtSeq(ctx context.Context, storeId uint, seq []string) (map[string]int, error) {
	out := make(map[string]int, len(seq))
	for _, v := range seq {
		out[v] = 0
	}
	if len(seq) == 0 {
		return out, nil
	}
	res, err := dao.ProductItem.Find(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemNumber: seq,
			StoreId:    storeId,
		},
	})
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return out, nil
	}
	for _, v := range res {
		out[v.ItemNumber] = 1
	}
	return out, nil
}

// GenBarcodeSeq 生成条码编号
func (s *sProductItem) GenBarcodeSeq(ctx context.Context, storeId uint) (string, error) {
	for {
		no, err := s.GetNextBarcodeSeq(ctx)
		if err != nil {
			return "", err
		}
		count, errCount := dao.ProductItemUnit.Count(ctx, &do.ProductItemUnitListInput{
			Where: do.ProductItemUnit{
				ItemBarcode: no,
				StoreId:     storeId,
			},
		})
		if errCount != nil {
			return "", errCount
		}
		if count > 0 {
			continue
		}
		return no, nil
	}
}
