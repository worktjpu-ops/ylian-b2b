package main

import (
	_ "yinglianai.com/internal/custom/pgsql"
	_ "yinglianai.com/internal/custom/redis"
	_ "yinglianai.com/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"yinglianai.com/internal/cmd"
	_ "yinglianai.com/internal/logic"
)

func main() {
	cmd.Main.Run(gctx.New())
}
