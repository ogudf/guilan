//go:build !linux

package mcnet

import "testing"

func TestListenSharedUnsupported(t *testing.T) {
	if _, err := listenShared("127.0.0.1:0"); err == nil {
		t.Fatal("shared")
	}
}
