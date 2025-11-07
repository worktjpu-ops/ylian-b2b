package internal

// SupplierBaseDao is the data access object for table shop_store_base.
//type SupplierBaseDao struct {
//	table   string              // table is the underlying table name of the DAO.
//	group   string              // group is the database configuration group name of current DAO.
//	columns SupplierBaseColumns // columns contains all the column names of Table for convenient usage.
//}

// SupplierBaseColumns defines and stores column names for table shop_store_base.
//type SupplierBaseColumns struct {
//	StoreId    string // 供应商编号
//	StoreName  string // 供应商名称
//	StoreType  string // 供应商的专属类型
//	PrimaryKey string // 主键
//}

// supplierBaseColumns holds the columns for table shop_store_base.
//var supplierBaseColumns = SupplierBaseColumns{
//	StoreId:    "store_id",
//	StoreName:  "store_name",
//	StoreType:  "store_type",
//	PrimaryKey: "store_id",
//}

// NewSupplierBaseDao creates and returns a new DAO object for table data access.
//func NewSupplierBaseDao() *SupplierBaseDao {
//	return &SupplierBaseDao{
//		group:   "shop",
//		table:   "shop_store_base",
//		columns: supplierBaseColumns,
//	}
//}

// Columns returns all column names of current dao.
//func (dao *SupplierBaseDao) Columns() SupplierBaseColumns {
//	return dao.columns
//}

// DB retrieves and returns the underlying raw database management object of current DAO.
//func (dao *SupplierBaseDao) DB() gdb.DB {
//	return g.DB("default")
//}

// Table returns the table name of current dao.
//func (dao *SupplierBaseDao) Table() string {
//	return dao.table
//}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
//func (dao *SupplierBaseDao) Ctx(ctx context.Context) *gdb.Model {
//	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
//}

// ListDx Find 查询数据
//func (dao *SupplierBaseDao) Listdx(ctx context.Context, in *do.SupplierBaseListInput) (out *do.SupplierBaseListOutput, err error) {
//	var (
//		m = dao.Ctx(ctx)
//	)

//	query := m.Where(in.Where).OmitNil()

//	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

//	out = &do.SupplierBaseListOutput{
//		Items: make([]*entity.SupplierBase, 0),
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
//func (dao *SupplierBaseDao) Add(ctx context.Context, in *do.SupplierBase) (lastInsertId int64, err error) {
//	data := do.SupplierBase{}
//	if err = gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
//}

// Edit 编辑
//func (dao *SupplierBaseDao) Edit(ctx context.Context, id any, in *do.SupplierBase) (int64, error) {
//	data := do.SupplierBase{}
//	if err := gconv.Scan(in, &data); err != nil {
//		return 0, err
//	}

//FieldsEx(dao.Columns().Id)
//	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
//}
