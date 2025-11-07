package gconv

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/lib/pq"
)

// Init 注册自定义类型转换器
func Init() error {
	return gconv.RegisterConverter(func(in g.Var) (*pq.Int32Array, error) {
		out := pq.Int32Array(gconv.Int32s(in.Val()))
		return &out, nil
	})
}
