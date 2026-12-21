package main

import (
	"github.com/mgenware/ku-builder/xcbuild"
)

const target = "libogg"

func main() {
	opt := &xcbuild.XCBuildOptions{
		DefaultTarget: target,
	}

	xcbuild.Build(opt)
}
