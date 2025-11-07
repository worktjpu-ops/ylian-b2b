package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gbuild"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	buildVersion = "unknown"
	buildDate    = "unknown"
	gitCommit    = "unknown"
)

var Version = gcmd.Command{
	Name:  "version",
	Usage: "version",
	Brief: "ylian version info",

	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		fmt.Printf("Version: %s\nBuild Date: %s\nGit Commit: %s\n", buildVersion, buildDate, gitCommit)
		g.Dump(gbuild.Info())
		return nil
	},
}

func init() {
	_ = Main.AddCommand(&Version)
}
