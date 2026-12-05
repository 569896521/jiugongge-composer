package prefs

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
)

// ErrExplorerUnavailable is returned when this process cannot open Explorer.
var ErrExplorerUnavailable = errors.New("只有 Windows 会打开资源管理器")

// SelectCommand is the Windows Explorer invocation that opens path's folder
// and selects the file. It does not start a process.
func SelectCommand(path string) (string, []string) {
	clean := filepath.Clean(path)
	return "explorer", []string{"/select," + clean}
}

// OpenFolder selects path in Explorer on Windows.
func OpenFolder(path string) error {
	if path == "" {
		return errors.New("还没有导出路径")
	}
	if runtime.GOOS != "windows" {
		return ErrExplorerUnavailable
	}
	exe, args := SelectCommand(path)
	return exec.Command(exe, args...).Start()
}
