//go:build !unix && !windows

package scores

import "os"

func replaceFile(source, destination string) error {
	return os.Rename(source, destination)
}
