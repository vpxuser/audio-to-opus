package main

import (
	yaklog "github.com/yaklang/yaklang/common/log"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	dir := "./audios"
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			yaklog.Error(err)
		}
		if d.IsDir() {
			return nil
		}
		var output string
		ext := filepath.Ext(path)
		if len(ext) > 0 {
			output = strings.TrimSuffix(path, ext)
		}
		output += ".opus"
		convert(path, output)
		return nil
	}); err != nil {
		yaklog.Fatal(err)
	}
}
