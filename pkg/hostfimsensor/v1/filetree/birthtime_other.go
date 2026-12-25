//go:build !linux

package filetree

import "time"

func birthTime(string, uint64, uint64, bool) time.Time {
	return time.Time{}
}
