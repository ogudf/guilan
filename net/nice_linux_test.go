package mcnet

import (
	"runtime"
	"syscall"
	"testing"
)

func TestLowerPriority(t *testing.T) {
	done := make(chan int)
	go func() {
		runtime.LockOSThread() // never unlocked: the thread dies with its priority
		lowerPriority()
		// The system call answers 20 - nice.
		v, err := syscall.Getpriority(syscall.PRIO_PROCESS, syscall.Gettid())
		if err != nil {
			v = -1
		}
		done <- v
	}()
	if v := <-done; v != 10 {
		t.Fatal("priority", v)
	}
}
