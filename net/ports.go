package mcnet

import (
	"errors"
	"net"
	"strconv"
	"sync"
	"syscall"
)

// claimed are the addresses this process listens on. With SO_REUSEPORT the
// system would let two of its servers take the same port.
var claimed = struct {
	sync.Mutex
	addrs map[string]bool
}{addrs: map[string]bool{}}

type claim struct {
	net.Listener
	release func()
}

func (c claim) Close() error {
	err := c.Listener.Close()
	c.release()
	return err
}

// ListenFrom listens on addr or, if its port is taken, on the lowest free one
// after it. Port 0 is left to the system. With shared, the port is opened with
// SO_REUSEPORT (Linux), and one held that way by another process counts as
// free: a replacement process that opens its servers in the same order gets the
// same ports as the one it replaces.
func ListenFrom(addr string, shared bool) (net.Listener, error) {
	listen := func(addr string) (net.Listener, error) { return net.Listen("tcp", addr) }
	if shared {
		listen = listenShared
	}
	host, service, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(service)
	if err != nil || port == 0 {
		return listen(addr)
	}
	claimed.Lock()
	defer claimed.Unlock()
	err = syscall.EADDRINUSE
	for ; port <= 65535; port++ {
		at := net.JoinHostPort(host, strconv.Itoa(port))
		if claimed.addrs[at] {
			continue
		}
		var ln net.Listener
		if ln, err = listen(at); err == nil {
			claimed.addrs[at] = true
			return claim{ln, sync.OnceFunc(func() {
				claimed.Lock()
				defer claimed.Unlock()
				delete(claimed.addrs, at)
			})}, nil
		}
		if !errors.Is(err, syscall.EADDRINUSE) {
			break
		}
	}
	return nil, err
}
