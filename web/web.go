package web

import (
	"embed"
	"io/fs"
)

var static embed.FS

func Files() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	return sub
}
