package cmd

import (
	"context"
	"fmt"
	"hash/crc32"
	"regexp"
	"time"

	"github.com/fatih/color"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/router"
	"yinglianai.com/internal/service"
)

type (
	cUpgrade struct {
		g.Meta `name:"upgrade" brief:"upgrade tools"`
	}
	cUpgradeOutput struct{}
	MigrationModel struct {
		ID            uint64 // 主键
		MigrationName string `orm:"migration_name"` // 迁移文件名称
		ExecutedAt    string `orm:"executed_at"`    // 迁移时间
		Checksum      string `orm:"checksum"`       // 文件校验和
		Status        string `orm:"status"`         // 迁移状态
		AppliedBy     string `orm:"applied_by"`     // 执行者
		Description   string `orm:"description"`    // 迁移描述
	}
)

type cUpgradeAuthInput struct {
	g.Meta `name:"auth" brief:"update auth"`
	API    bool `name:"api" d:"true" brief:"update api auth (default is true)"`
	Store  bool `name:"store" d:"true" brief:"update api store role (default is true)"`
}

// Auth 升级店铺 api 权限
func (c *cUpgrade) Auth(ctx context.Context, in cUpgradeAuthInput) (_ *cUpgradeOutput, err error) {
	s := g.Server(gcmd.GetOptWithEnv("service.name", "ylian").String())
	if in.API {
		err = c.updateApiAuth(ctx, s)
		if err != nil {
			g.Log().Error(ctx, err)
			return nil, err
		}
	}
	if in.Store {
		err = service.StoreRole().Init(ctx)
		if err != nil {
			g.Log().Error(ctx, err)
		}
	}
	return nil, err
}

func (c *cUpgrade) updateApiAuth(ctx context.Context, s *ghttp.Server) error {
	url := fmt.Sprintf("http://%s%s/internal/upgrade/auth", "127.0.0.1", s.GetListenedAddress())
	echo := g.Client().Timeout(5*time.Second).PostContent(ctx, url)
	if echo == "ok" {
		g.Log().Warningf(ctx, "get localhost resp %s", echo)
		return nil
	}
	router.InitRouter(s)
	err := s.Start()
	if err != nil {
		return err
	}

	return router.UpdateAuthPolicy(s)
}

func (_ *cUpgrade) hasMigrationTable(ctx context.Context, tableName string) (bool, error) {
	tables, err := g.DB().Tables(ctx)
	if err != nil {
		return false, err
	}
	for _, table := range tables {
		if table == tableName {
			return true, nil
		}
	}
	return false, nil
}

func (c *cUpgrade) createMigrationTable(ctx context.Context, tableName string) error {
	if ok, _ := c.hasMigrationTable(ctx, tableName); ok {
		return nil
	}
	_, err := g.DB().Exec(ctx, fmt.Sprintf(`CREATE TABLE %s (
    id SERIAL8 PRIMARY KEY,          -- 自增主键
    migration_name VARCHAR(255) NOT NULL,  -- 迁移文件的名称
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- 应用时间，默认为当前时间
    checksum VARCHAR(32) NOT NULL,     -- 文件的校验和，用于验证文件完整性
    status VARCHAR(50) NOT NULL,    -- 迁移状态，如 '成功' 或 '失败'
    applied_by VARCHAR(255),  -- 执行迁移的用户
    description TEXT               -- 迁移的描述信息
);`, tableName))
	return err
}

type cUpgradeMigrationInput struct {
	g.Meta   `name:"migration" brief:"migration db"`
	Scan     bool   `name:"scan" v:"required" brief:"scan sql dirs, Warning Warning Warning"`
	Filename string `name:"filename" arg:"true" brief:"need migration filename"`
}

type fileContent struct {
	filename string
	content  []byte
	checksum string
}

func (c fileContent) String() string {
	return c.filename + " (" + c.checksum + ") \n"
}

// Migration 迁移数据库
func (c *cUpgrade) Migration(ctx context.Context, in cUpgradeMigrationInput) (_ *cUpgradeOutput, err error) {
	var (
		tableName          = "migration_history"
		sqlDir             = "manifest/sql"
		migrations         []*MigrationModel
		inputFiles         []string
		needMigrationFiles []*fileContent
	)
	g.Log().SetAsync(false)
	g.Log().SetStack(false)

	err = c.createMigrationTable(ctx, tableName)
	if err != nil {
		return nil, err
	}
	err = g.DB().Model(tableName).Safe().Ctx(ctx).Scan(&migrations)
	if err != nil {
		g.Log().Fatalf(ctx, "Failed to fetch migration history: %v", err)
	}

	if in.Scan {
		re := regexp.MustCompile(`20\d{6}`)
		list, _ := gfile.ScanDirFunc(sqlDir, "*", false, func(path string) string {
			if gfile.Ext(path) != ".sql" {
				return ""
			}
			date := re.FindString(path)
			if date == "" {
				g.Log().Debugf(ctx, "filename is not match date, %s", path)
				return ""
			}

			return path
		})
		if len(list) == 0 {
			g.Log().Fatalf(ctx, "sql dir is empty, %s", sqlDir)
		}
		inputFiles = gfile.SortFiles(list)
	} else {
		if in.Filename == "" {
			g.Log().Fatalf(ctx, "filename is empty")
		}
		filename := gfile.Abs(in.Filename)
		if exists := gfile.Exists(in.Filename); !exists {
			g.Log().Fatalf(ctx, "filename is not exists, %s", filename)
		}
		if gfile.Ext(filename) != ".sql" {
			g.Log().Fatalf(ctx, "filename not is .sql, %s", filename)
		}
		inputFiles = append(inputFiles, filename)
	}

	for _, file := range inputFiles {
		elems := &fileContent{
			filename: file,
			content:  gfile.GetBytes(file),
			checksum: fmt.Sprintf("%x", crc32.ChecksumIEEE(gfile.GetBytes(file))),
		}

		skip := false
		for _, migration := range migrations {
			if migration.Checksum == elems.checksum && migration.Status == "success" {
				skip = true
				g.Log().Debugf(ctx, "the file need is executed, %s (%s)", file, elems.checksum)
				break
			}
		}
		if !skip {
			needMigrationFiles = append(needMigrationFiles, elems)
		}
	}
	fmt.Println("You are about to execute the following migration files:")
	for _, filename := range needMigrationFiles {
		color.Yellow(filename.String())
	}
	confirm := gcmd.Scan("Confirm by typing [Y] or cancel with [N/n]: ")
	if !(confirm == "y" || confirm == "Y" || confirm == "yes") {
		g.Log().Info(ctx, "Cancel Execution")
		return
	}

	for _, elems := range needMigrationFiles {
		status := "success"
		g.Log().Infof(ctx, "exec filename: %v", elems.filename)

		err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			_, execErr := tx.Ctx(ctx).Exec(string(elems.content))
			return execErr
		})
		if err != nil {
			status = "failed"
		}
		_, err = g.DB().Model(tableName).OmitNil().Insert(g.Map{
			"migration_name": elems.filename,
			"executed_at":    gconv.String(gtime.Now()),
			"checksum":       elems.checksum,
			"status":         status,
		})
	}
	return nil, err
}

type cUpgradeStoreDefaultWarehouseInput struct {
	g.Meta  `name:"store_default_warehouse" brief:"StoreDefaultWarehouse"`
	StoreId uint `name:"store_id" arg:"true" brief:"need upgrade store, default is all"`
}

// StoreDefaultWarehouse 升级默认店铺
func (_ *cUpgrade) StoreDefaultWarehouse(ctx context.Context, in cUpgradeStoreDefaultWarehouseInput) (_ *cUpgradeOutput, err error) {
	m := dao.StoreBase.Ctx(ctx).Fields(dao.StoreBase.Columns().StoreId)
	if in.StoreId > 0 {
		m = m.Where(dao.StoreBase.Columns().StoreId, in.StoreId)
	} else {
		sub := dao.WarehouseBase.Ctx(ctx).Fields(dao.WarehouseBase.Columns().StoreId).Group(dao.WarehouseBase.Columns().StoreId)
		m = m.WhereNotIn(dao.StoreBase.Columns().StoreId, sub)
	}

	m.Chunk(500, func(result gdb.Result, err error) bool {
		var warehouse []*do.WarehouseBase
		err = result.Structs(&warehouse)
		if err != nil {
			g.Log().Error(ctx, err)
			return false
		}
		for _, v := range warehouse {
			v.Name = "默认仓库"
			v.Number = "0001"
			v.Enable = 1
			v.IsDefault = 1

		}
		insert, err := dao.WarehouseBase.Ctx(ctx).OmitEmptyData().Data(warehouse).Insert()
		if err != nil {
			g.Log().Error(ctx, err)
			return false
		}
		affected, err := insert.RowsAffected()
		if err != nil {
			return false
		}
		g.Log().Info(ctx, "insert:", affected)
		return true
	})

	return nil, err
}

type cUpgradeStoreBalanceInput struct {
	g.Meta  `name:"store_init_balance" brief:"UpgradeStoreBalance"`
	StoreId uint `name:"store_id" arg:"true" brief:"need upgrade store, default is all"`
}

// UpgradeStoreBalance 升级店铺余额
func (_ *cUpgrade) UpgradeStoreBalance(ctx context.Context, in cUpgradeStoreBalanceInput) (_ *cUpgradeOutput, err error) {
	where := do.StoreBase{
		StoreType: consts.StoreTypeSeller,
	}
	if in.StoreId > 0 {
		where.StoreId = in.StoreId
	}
	stores, err := dao.StoreBase.Find(ctx, &model.StoreBaseListInput{
		Where: where,
	})
	if err != nil {
		return nil, err
	}
	for _, v := range stores {
		err = service.StoreBank().InitOnlineBalance(ctx, &model.StoreBankInitOfflineBalanceInput{
			UserId:  consts.ADMIN_PLANTFORM_USERID,
			StoreId: v.StoreId,
		})
		if err != nil {
			return nil, err
		}
		err = service.StoreBank().InitOffline(ctx, &model.StoreBankInitOfflineInput{
			UserId:  consts.ADMIN_PLANTFORM_USERID,
			StoreId: v.StoreId,
		})
		if err != nil {
			return nil, err
		}
	}
	return nil, err
}
func init() {
	_ = Main.AddObject(&cUpgrade{})
}
