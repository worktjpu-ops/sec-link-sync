package main

import (
	_ "defu.com/tunnel/utils/pgsql"

	_ "defu.com/tunnel/internal/logic"

	"defu.com/tunnel/internal/cmd"

	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	cmd.Main.Run(gctx.New())
}
