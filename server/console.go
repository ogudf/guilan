package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/ogudf/guilan/protocol"
)

// Console is the terminal of a server: each line of in is run as a console
// command and the replies go to out. It returns on "parar" or "stop", or when
// ctx ends. End of input only stops reading, so a server started without stdin
// keeps running. current may return nil while the server is off.
func Console(ctx context.Context, current func() *Server, in io.Reader, out io.Writer) {
	fmt.Fprintln(out, "Modo terminal. Digite comandos (ajuda) ou \"parar\" para desligar.")
	lines := make(chan string)
	go func() {
		s := bufio.NewScanner(in)
		for s.Scan() {
			select {
			case lines <- s.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case l := <-lines:
			switch l = strings.TrimSpace(l); l {
			case "":
			case "parar", "stop":
				return
			default:
				if s := current(); s != nil {
					s.Execute(strings.TrimPrefix(l, "/"), func(t protocol.Text) { fmt.Fprintln(out, t.Plain()) })
				} else {
					fmt.Fprintln(out, "servidor desligado")
				}
			}
		}
	}
}
