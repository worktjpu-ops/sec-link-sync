package mssql

import (
	"database/sql"
	"github.com/gogf/gf/contrib/drivers/mssql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/genv"
)

type Driver struct {
	*mssql.Driver
}

var (
	host = genv.Get("MSSQL_HOST").String()
	user = genv.Get("MSSQL_USER").String()
	pass = genv.Get("MSSQL_PASS").String()
	port = genv.Get("MSSQL_PORT").String()
	name = genv.Get("MSSQL_DB").String()
)

func init() {
	if err := gdb.Register(`mssql`, New()); err != nil {
		panic(err)
	}
}

func New() gdb.Driver {
	return &Driver{}
}

func (d *Driver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &Driver{&mssql.Driver{Core: core}}, nil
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
