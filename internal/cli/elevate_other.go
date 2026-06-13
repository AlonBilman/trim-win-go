//go:build !windows

package cli

import "errors"

func launchElevatedCleanup() error {
	return errors.New("elevation helper is only available on Windows")
}
