package main

import (
	"github.com/mgenware/ku-builder/xcbuild"
)

const target = "libogg"

func main() {
	opt := &xcbuild.XCBuildOptions{
		DefaultTarget: target,
		GetModuleMapTargets: func(ctx *xcbuild.XCContext) []string {
			return []string{target}
		},
	}

	xcbuild.Build(opt)
}
