package handler

import (
	"os"

	"github.com/vulnmgr/vulnmgr/pkg/utils"
)

func randHex(n int) string { return utils.RandHex(n) }
func mkdirAll(p string) error { return utils.MkdirAll(p) }
func createFile(p string) (*os.File, error) { return os.Create(p) }
