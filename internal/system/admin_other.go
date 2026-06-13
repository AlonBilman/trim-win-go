//go:build !windows

package system

import "os"

func IsAdmin() bool {
	return os.Geteuid() == 0
}
