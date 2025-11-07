package casbin

import (
	"context"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"
	"github.com/gogf/gf/v2/os/gctx"
)

const myModel = `
[request_definition]
r = sub, obj

[policy_definition]
p = sub, obj, method

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && keyMatch(r.obj, p.obj)
`

//todo 上面修改特殊权限

// NewCasbin 创建一个校验器
// #ptype, name, api
// # Create, Read, Update, and Delete (CRUD) 代表资源动作
// # res: 开始代表的是资源
// # role: 开始代表权限组
// # user: 开始代表用户
// #
// p, res:user:c, /user
//
// g, role:1, res:user:c
//
// g, user:1, role:1
func NewCasbin(ctx context.Context) (*casbin.Enforcer, error) {
	m, err := casbinmodel.NewModelFromString(myModel)
	if err != nil {
		panic("casbin model init failed: " + err.Error())
	}
	a, err := NewAdapter(ctx, "account")
	if err != nil {
		panic("casbin NewAdapter init failed: " + err.Error())
	}

	return casbin.NewEnforcer(m, a)
}

var defaultCasbin *casbin.Enforcer

// DefaultCasbin 获取默认 casbin
func DefaultCasbin() *casbin.Enforcer {
	if defaultCasbin == nil {
		var err error
		defaultCasbin, err = NewCasbin(gctx.New())
		if err != nil {
			panic("casbin init failed: " + err.Error())
		}
	}
	return defaultCasbin
}
