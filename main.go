package main

import (
	//_ "github.com/denisenkom/go-mssqldb"

	_ "defu.com/tunnel/utils/mssql"

	_ "defu.com/tunnel/internal/logic"

	"defu.com/tunnel/internal/cmd"

	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	cmd.Main.Run(gctx.New())
}
