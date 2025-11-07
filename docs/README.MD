
---

## 💡 系统亮点：

> 1. Goframe 框架开发。
> 2. 【前端】Web PC 管理端 Vue + Element UI + Element Plus。
> 3. 【前端】移动端使用 Uniapp 框架，前后端分离开发。
> 4. 标准 RESTful 接口、标准数据传输，逻辑层次更明确，更多的提高api复用。
> 5. 支持 Redis 队列，降低流量高峰，解除耦合，高可用。
> 6. 数据导出，方便个性化分析。
> 7. 数据统计分析,使用ECharts图表统计，实现用户、产品、订单、资金等统计分析。
> 8. 后台多种角色，多重身份权限管理，权限可以控制到按钮级别的操作。
---

## 💻 运行环境及框架：

~~~
1.	移动端 uniapp 开发框架 可生成 H5 公众号 微信小程序
2.	WEB PC 管理后台使用 Vue + Element UI 开发 兼容主流浏览器 ie11+
3.	后台服务 Go Goframe + Pgsql + redis
4.	运行环境 linux 和 windows 等都支持,只要有 Go 环境和对应的数据库 redis
5.	运行条件 Go 1.22+
~~~

---

## 🧭 项目代码包介绍

~~~
1. ylian_admin              WEB程序          PC端管理端 VUE3 + ElementUi + Element Plus
2. ylian_supplyer_admin     供应商 PC 管理    PC买家端 VUE3 + ElementUi + Element Plus
2. ylian_app                采购商 app       UniApp标准开发(H5 + 微信小程序)
3. Go后端                    Api             Go Goframe
4. 接口文档                   Api对应的接口文档也可以部署项目后查看
~~~

## 开发本项目需要先了解
1. go 语言基础，go 语言规范 https://github.com/xxjwxc/uber_go_guide_cn
2. 熟读 goframe 框架文档 https://goframe.org/docs/cli
3. pgsql 数据库操作
4. redis 数据库操作


## 运行
```shell
# 在 window 环境下，根据 `.env.dev` 文件配置数据库信息，然后执行以下命令
go run main.go


# 在 linux 环境下，需要结合 deploy_manager 项目进行运行
make image 制作镜像
make restart 重新编译 image，重新启动 ylian

# 然后即可访问 api 接口 http://localhost:8000/swagger-ui/
```

### 关于 dao

在数据建表后，执行命令生成 dao 相关文件

```bash
gf gen dao -l "pgsql:user:pass@tcp(localhost:5432)/ylian_dev?" -j Snake -t 完整表面 --removePrefix 表前缀 -g 连接组
```

 如

```bash
gf gen dao -l "pgsql:user:pass@tcp(localhost:5432)/ylian_dev?" -j Snake -t sys_config_base --removePrefix sys_ -g sys
```

输出

```txt
generated: internal/dao/internal/config_base.go -- 不允许修改这个文件
generated: internal/dao/config_base.go -- 需要修改添加公共函数
generated: internal/model/do/config_base.go -- 不要修改这个文件，自定义结构体添加到 model 包下
generated: internal/model/entity/config_base.go -- 不允许修改这个文件
done!
```

然后修改文件 `internal/dao/config_base.go` 添加功能函数

```diff
 package dao
 
 import (
+       "yinglianai.com/internal/dao/global"
        "yinglianai.com/internal/dao/internal"
+       "yinglianai.com/internal/model/entity"
 )
 
 // internalConfigBaseDao is internal type for wrapping internal DAO implements.
 type internalConfigBaseDao = *internal.ConfigBaseDao
 
+// internalConfigBaseWrapper is an internal type alias for wrapping the common functionality.
+type internalConfigBaseWrapper = *global.CommonWrapper[*entity.ConfigBase]
+
 // configBaseDao is the data access object for table sys_config_base.
 // You can define custom methods on it to extend its functionality as you wish.
 type configBaseDao struct {
        internalConfigBaseDao
+       internalConfigBaseWrapper
 }
 
 var (
+       configBase        = internal.NewConfigBaseDao()
+       configBaseWrapper = &global.CommonWrapper[*entity.ConfigBase]{IDBWrapper: configBase, Pri: configBase.Columns().ConfigKey}
        // ConfigBase is globally public accessible object for table sys_config_base operations.
        ConfigBase = configBaseDao{
-               internal.NewConfigBaseDao(),
+               configBase,
+               configBaseWrapper,
        }
 )
// Fill with you ideas below.
```

> 其中 configBase.Columns().ConfigKey 是这个表的主键

这样就通过 golang 组合结构体的方式获得公共函数 `Get`、`Add`、`Find`、 `Filter`。。。就可以直接使用了，免得复制粘贴修改

```go
package model

// BaseListInput 是 ml.BaseList 的别名，是一个通用的查询结构体，可以包含条件，排序等功能
type BaseListInput = ml.BaseList
```

`CommonWrapper` 提供更高的扩展性和灵活性，如

```go
// where 会直接透传给 Model.Where() 方法的，可以自定义	model.BaseListInput 无法满足的高级条件
where := dao.ConfigBase.Ctx(ctx).Builder().Where(dao.ConfigBase.Columns().ConfigBuildin, false)
// 或者条件是结构体
where = do.ConfigBase{ConfigTypeId: id}
// 查询一个 带分页的 *ml.Pagination[*entity.ConfigBase] 数据
list, err := dao.ConfigBase.List(ctx, &model.BaseListInput{
  Page: 1,
  Size: 3,
  Sort: "desc",
  Sidx: dao.ConfigBase.Columns().ConfigSort,
  WhereExt: []*ml.WhereExt{{
    Column: dao.ConfigBase.Columns().ConfigSort,
    Val:    10,
    Symbol: ml.GT,
  }},
}, where)

// Find 方法同理
// 查询一个 带分页的 []*entity.ConfigBase 数据
find, err := dao.ConfigBase.Find(ctx, &model.BaseListInput{
  Page: 1,
  Size: 3,
  Sort: "desc",
  Sidx: dao.ConfigBase.Columns().ConfigSort,
  WhereExt: []*ml.WhereExt{{
    Column: dao.ConfigBase.Columns().ConfigSort,
    Val:    10,
    Symbol: ml.GT,
  }},
}, where)
// 查询总数
dao.ConfigBase.Count(ctx, &model.BaseListInput{}, where)
```

因为`List` 或 `Find` 返回的是固定内容，当需要用到 `model.BaseListInput` 传参并且自定义查询的结构体时，就可以通过更底层的 `Filter` 来实现

```go
customList := dao.ConfigBase.Filter(ctx, &model.BaseListInput{
  Page: 1,
  Size: 3,
  Sort: "desc",
  Sidx: dao.ConfigBase.Columns().ConfigSort,
  WhereExt: []*ml.WhereExt{{
    Column: dao.ConfigBase.Columns().ConfigSort,
    Val:    10,
    Symbol: ml.GT,
  }},
}, where)
// 追加其他条件
customList = customList.WhereGT(dao.ConfigBase.Columns().ConfigTypeId, 0)

// 自定义结构
var customConfig []struct {
  ConfigKey   string `json:"config_key,omitempty"`
  ConfigTitle string `json:"config_title,omitempty"`
  ConfigValue string `json:"config_value,omitempty"`
}

err = customList.Limit(10).Scan(&customConfig)
if err != nil {
  return nil, err
}
// 这样就能通过 model.BaseListInput 传参时，同时也能高效复用代码
```



模型关联

https://goframe.org/docs/core/gdb-chaining-relation-scan-list
