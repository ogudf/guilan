package mcnet

import (
	"fmt"
	"net"
	"runtime/debug"
	"time"

	"github.com/ogudf/guilan/protocol"
)

// LANMessage is the datagram of "Open to LAN" discovery.
func LANMessage(motd string, port int) string {
	return fmt.Sprintf("[MOTD]%s[/MOTD][AD]%d[/AD]", protocol.ParseMarkup(motd).Legacy(), port)
}

func (l *Listener) announce() {
	defer l.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			l.cfg.Log.Error("panic in LAN announcer", "panic", r, "stack", string(debug.Stack()))
		}
	}()
	port := l.ln.Addr().(*net.TCPAddr).Port
	group := &net.UDPAddr{IP: net.IPv4(224, 0, 2, 60), Port: 4445}
	t := time.NewTicker(1500 * time.Millisecond)
	defer t.Stop()
	var conn *net.UDPConn
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()
	for {
		select {
		case <-l.ctx.Done():
			return
		case <-t.C:
		}
		opt := l.cfg.Options()
		if !opt.LAN {
			continue
		}
		if conn == nil {
			c, err := net.DialUDP("udp4", nil, group)
			if err != nil {
				continue // no network yet
			}
			conn = c
		}
		if _, err := conn.Write([]byte(LANMessage(opt.MOTD, port))); err != nil {
			conn.Close()
			conn = nil
		}
	}
}
