package mcnet

import "testing"

func TestListenShared(t *testing.T) {
	a, err := listenShared("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := listenShared(a.Addr().String())
	if err != nil {
		t.Fatal("the port is not shared:", err)
	}
	b.Close()
}
