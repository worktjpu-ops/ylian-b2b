package do

type ItemListKeyOutput struct {
	Items   []uint64 // 列表
	Page    int      // 分页号码
	Total   int      // 总页数
	Records int      // 数据总数
	Size    int      // 单页数量
}
