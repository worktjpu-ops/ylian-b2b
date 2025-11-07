package internal

// BuyerBaseDao is the data access object for table shop_store_base.
//type BuyerBaseDao struct {
//	table   string           // table is the underlying table name of the DAO.
//	group   string           // group is the database configuration group name of current DAO.
//	columns BuyerBaseColumns // columns contains all the column names of Table for convenient usage.
//}

// BuyerBaseColumns defines and stores column names for table shop_store_base.
//type BuyerBaseColumns struct {
//	StoreId    string // 供应商编号
//	StoreName  string // 供应商名称
//	StoreType  string // 供应商的专属类型
//	PrimaryKey string // 主键
//}

// buyerBaseColumns holds the columns for table shop_store_base.
//var buyerBaseColumns = BuyerBaseColumns{
//	StoreId:    "store_id",
//	StoreName:  "store_name",
//	StoreType:  "store_type",
//	PrimaryKey: "store_id",
//}

// NewBuyerBaseDao creates and returns a new DAO object for table data access.
//func NewBuyerBaseDao() *BuyerBaseDao {
//	return &BuyerBaseDao{
//		group:   "shop",
//		table:   "shop_store_base",
//		columns: buyerBaseColumns,
//	}
//}

// Columns returns all column names of current dao.
//func (dao *BuyerBaseDao) Columns() BuyerBaseColumns {
//	return dao.columns
//}

// DB retrieves and returns the underlying raw database management object of current DAO.
//func (dao *BuyerBaseDao) DB() gdb.DB {
//	return g.DB("default")
//}

// Table returns the table name of current dao.
//func (dao *BuyerBaseDao) Table() string {
//	return dao.table
//}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
//func (dao *BuyerBaseDao) Ctx(ctx context.Context) *gdb.Model {
//	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
//}

// ListDx Find 查询数据
//func (dao *BuyerBaseDao) Listdx(ctx context.Context, in *do.BuyerBaseListInput) (out *do.BuyerBaseListOutput, err error) {
//	var (
//		m = dao.Ctx(ctx)
//	)

//	query := m.Where(in.Where).OmitNil()

//	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

//	out = &do.BuyerBaseListOutput{
//		Items: make([]*entity.BuyerBase, 0),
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
//func (dao *BuyerBaseDao) Add(ctx context.Context, in *do.BuyerBase) (lastInsertId int64, err error) {
//	data := do.BuyerBase{}
//	if err = gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
//}

// Edit 编辑
//func (dao *BuyerBaseDao) Edit(ctx context.Context, id any, in *do.BuyerBase) (int64, error) {
//	data := do.BuyerBase{}
//	if err := gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//FieldsEx(dao.Columns().Id)
//	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
//}
