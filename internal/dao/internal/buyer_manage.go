package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"math"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// BuyerManageDao is the data access object for table shop_store_base.
type BuyerManageDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns BuyerManageColumns // columns contains all the column names of Table for convenient usage.
}

// BuyerManageColumns defines and stores column names for table shop_store_base.
type BuyerManageColumns struct {
	StoreId                string // 供应商编号
	StoreName              string // 供应商名称
	StoreAddress           string // 地址
	CompanyContacter       string // 供应商联系人
	CompanyPhone           string // 供应商联系电话
	CompanyBusinessLicense string // 供应商营业执照
	CompanyCode            string // 供应商推荐码
	PrimaryKey             string // 主键
}

// buyerManageColumns holds the columns for table shop_store_base.
var buyerManageColumns = BuyerManageColumns{
	StoreId:                "store_id",
	StoreName:              "store_name",
	StoreAddress:           "store_address",
	CompanyContacter:       "company_contacter",
	CompanyPhone:           "company_phone",
	CompanyBusinessLicense: "company_business_license",
	CompanyCode:            "company_code",
	PrimaryKey:             "store_id",
}

// NewBuyerManageDao creates and returns a new DAO object for table data access.
func NewBuyerManageDao() *BuyerManageDao {
	return &BuyerManageDao{
		group:   "shop",
		table:   "shop_store_base",
		columns: buyerManageColumns,
	}
}

// Columns returns all column names of current dao.
func (dao *BuyerManageDao) Columns() BuyerManageColumns {
	return dao.columns
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BuyerManageDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *BuyerManageDao) Table() string {
	return dao.table
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BuyerManageDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// ListDx Find 查询数据
func (dao *BuyerManageDao) Listdx(ctx context.Context, in *do.BuyerManageListInput) (out *do.BuyerManageListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.BuyerManageListOutput{
		Items: make([]*entity.BuyerManage, 0),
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
	query = query.Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// Add 新增
func (dao *BuyerManageDao) Add(ctx context.Context, in *do.BuyerManage) (lastInsertId int64, err error) {
	data := do.BuyerManage{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *BuyerManageDao) Edit(ctx context.Context, id any, in *do.BuyerManage) (int64, error) {
	data := do.BuyerManage{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}
