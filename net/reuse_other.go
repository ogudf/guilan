//go:build !linux

package mcnet

import (
	"errors"
	"net"
)

func listenShared(string) (net.Listener, error) {
	return nil, errors.New("mcnet: port sharing needs Linux")
}
