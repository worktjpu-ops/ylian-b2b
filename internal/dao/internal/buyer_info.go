package internal

// BuyerInfoDao is the data access object for table shop_store_info.
//type BuyerInfoDao struct {
//	table   string           // table is the underlying table name of the DAO.
//	group   string           // group is the database configuration group name of current DAO.
//	columns BuyerInfoColumns // columns contains all the column names of Table for convenient usage.
//}

// BuyerInfoColumns defines and stores column names for table shop_store_info.
//type BuyerInfoColumns struct {
//	StoreId                string // 供应商编号
//	StoreAddress           string // 供应商地址
//	CompanyContacter       string // 供应商联系人
//	CompanyPhone           string // 供应商联系电话
//	CompanyBusinessLicense string // 供应商营业执照
//	CompanyCode            string // 推荐码
//	PrimaryKey             string // 主键
//}

// buyerInfoColumns holds the columns for table shop_store_info.
//var buyerInfoColumns = BuyerInfoColumns{
//	StoreId:                "store_id",
//	StoreAddress:           "store_address",
//	CompanyContacter:       "company_contacter",
//	CompanyPhone:           "company_phone",
//	CompanyBusinessLicense: "company_business_license",
//	CompanyCode:            "company_code",
//	PrimaryKey:             "store_id",
//}

// NewBuyerInfoDao creates and returns a new DAO object for table data access.
//func NewBuyerInfoDao() *BuyerInfoDao {
//	return &BuyerInfoDao{
//		group:   "shop",
//		table:   "shop_store_info",
//		columns: buyerInfoColumns,
//	}
//}

// Columns returns all column names of current dao.
//func (dao *BuyerInfoDao) Columns() BuyerInfoColumns {
//	return dao.columns
//}

// DB retrieves and returns the underlying raw database management object of current DAO.
//func (dao *BuyerInfoDao) DB() gdb.DB {
//	return g.DB("default")
//}

// Table returns the table name of current dao.
//func (dao *BuyerInfoDao) Table() string {
//	return dao.table
//}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
//func (dao *BuyerInfoDao) Ctx(ctx context.Context) *gdb.Model {
//	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
//}

// ListDx Find 查询数据
//func (dao *BuyerInfoDao) Listdx(ctx context.Context, in *do.BuyerInfoListInput) (out *do.BuyerInfoListOutput, err error) {
//	var (
//		m = dao.Ctx(ctx)
//	)

//	query := m.Where(in.Where).OmitNil()

//	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

//	out = &do.BuyerInfoListOutput{
//		Items: make([]*entity.BuyerInfo, 0),
//	}

//	out.Page = in.Page
//	out.Size = in.Size

// 查询记录总数
//	count, err1 := query.Count()
//	if err1 != nil {
//		return out, err1
//	}

//	out.Records = count
//	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

// 排序
//	query = ml.BuildOrder(query, in.Sidx, in.Sort)
//	if len(in.Order) > 0 {
//		for _, it := range in.Order {
//			query = ml.BuildOrder(query, it.Sidx, it.Sort)
//		}
//	}

// 分页
//	query = query.Page(in.Page, in.Size)

// 对象转换
//	if err := query.Scan(&out.Items); err != nil {
//		return out, err
//	}

//	return out, nil
//}

// Add 新增
//func (dao *BuyerInfoDao) Add(ctx context.Context, in *do.BuyerInfo) (lastInsertId int64, err error) {
//	data := do.BuyerInfo{}
//	if err = gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
//}

// Edit 编辑
//func (dao *BuyerInfoDao) Edit(ctx context.Context, id any, in *do.BuyerInfo) (int64, error) {
//	data := do.BuyerInfo{}
//	if err := gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//FieldsEx(dao.Columns().Id)
//	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
//}
