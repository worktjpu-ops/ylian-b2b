package pgsql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/genv"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

type Driver struct {
	*pgsql.Driver
}

var (
	host = genv.Get("PGSQL_HOST").String()
	user = genv.Get("PGSQL_USER").String()
	pass = genv.Get("PGSQL_PASS").String()
	port = genv.Get("PGSQL_PORT").String()
	name = genv.Get("PGSQL_DB").String()
)

func init() {
	if err := gdb.Register(`pgsql`, New()); err != nil {
		panic(err)
	}
}

// New create and returns a driver that implements gdb.Driver, which supports operations for PostgreSql.
func New() gdb.Driver {
	return &Driver{}
}

func (d *Driver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &Driver{&pgsql.Driver{Core: core}}, nil
}

func (d *Driver) GetConfig() *gdb.ConfigNode {
	return d.overrideFromEnv(d.Driver.GetConfig())
}

func (d *Driver) Open(config *gdb.ConfigNode) (db *sql.DB, err error) {
	return d.Driver.Open(d.overrideFromEnv(config))
}

func (d *Driver) overrideFromEnv(config *gdb.ConfigNode) *gdb.ConfigNode {
	config.Host = d.valueDef(host, config.Host)
	config.User = d.valueDef(user, config.User)
	config.Pass = d.valueDef(pass, config.Pass)
	config.Port = d.valueDef(port, config.Port)
	config.Name = d.valueDef(name, config.Name)
	return config
}

func (d *Driver) valueDef(val, def string) string {
	if val != "" {
		return val
	}
	return def
}

// CheckLocalTypeForField see [pgsql.Driver.CheckLocalTypeForField]
func (d *Driver) CheckLocalTypeForField(ctx context.Context, fieldType string, fieldValue interface{}) (gdb.LocalType, error) {
	var typeName string
	match, _ := gregex.MatchString(`(.+?)\((.+)\)`, fieldType)
	if len(match) == 3 {
		typeName = gstr.Trim(match[1])
	} else {
		typeName = fieldType
	}
	typeName = strings.ToLower(typeName)
	switch typeName {
	case
		"_numeric":
		return gdb.LocalTypeInt64Slice, nil

	default:
		return d.Core.CheckLocalTypeForField(ctx, fieldType, fieldValue)
	}
}

// ConvertValueForLocal see github.com/gogf/gf/contrib/drivers/pgsql/Driver/ConvertValueForLocal
func (d *Driver) ConvertValueForLocal(ctx context.Context, fieldType string, fieldValue interface{}) (interface{}, error) {
	typeName, _ := gregex.ReplaceString(`\(.+\)`, "", fieldType)
	typeName = strings.ToLower(typeName)
	switch typeName {
	// numeric slice.
	case
		"_numeric":
		return gconv.Float64s([]byte(gstr.ReplaceByMap(gconv.String(fieldValue), map[string]string{"{": "[", "}": "]"}))), nil

	default:
		return d.Driver.ConvertValueForLocal(ctx, fieldType, fieldValue)
	}
}
