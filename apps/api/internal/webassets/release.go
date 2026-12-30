//go:build radix_release

package webassets

import (
	"embed"
	"io/fs"
)

//go:embed dist
var release embed.FS

func Frontend() fs.FS {
	assets, err := fs.Sub(release, "dist")
	if err != nil {
		panic(err)
	}
	return assets
}
