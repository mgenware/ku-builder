package ku

import (
	"path/filepath"
	"testing"
)

func TestVerifyFilePathUsesBuilderSettings(t *testing.T) {
	root := t.TempDir()
	outLib := filepath.Join(root, "out", "lib")
	distLib := filepath.Join(root, "dist", "lib")
	for _, tc := range []struct {
		name      string
		sdk       SDKEnum
		libType   LibType
		distBuild bool
		want      string
	}{
		{name: "static-out", sdk: SDKMacos, libType: LibTypeStatic, want: filepath.Join(outLib, "libexample.a")},
		{name: "static-dist", sdk: SDKMacos, libType: LibTypeStatic, distBuild: true, want: filepath.Join(distLib, "libexample.a")},
		{name: "dynamic-out", sdk: SDKMacos, libType: LibTypeDynamic, want: filepath.Join(outLib, "libexample.dylib")},
		{name: "dynamic-dist", sdk: SDKMacos, libType: LibTypeDynamic, distBuild: true, want: filepath.Join(distLib, "libexample.dylib")},
		{name: "android-dynamic", sdk: SDKAndroid, libType: LibTypeDynamic, distBuild: true, want: filepath.Join(distLib, "libexample.so")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &Builder{
				BuildEnv:  &BuildEnv{OutLibDir: outLib, DistLibDir: distLib},
				OS:        &OSEnv{SDK: tc.sdk},
				LibType:   tc.libType,
				distBuild: tc.distBuild,
			}
			if got := b.getVerifyFilePath("libexample", b.LibType); got != tc.want {
				t.Errorf("verification path = %q, want %q", got, tc.want)
			}
		})
	}
}
