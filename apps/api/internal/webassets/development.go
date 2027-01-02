//go:build !radix_release

package webassets

import "io/fs"

// Frontend returns nil when the binary was built without Vite assets.
func Frontend() fs.FS { return nil }
