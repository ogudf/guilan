package mcnet

import "syscall"

// lowerPriority renices the calling thread (the caller has locked it).
func lowerPriority() { syscall.Setpriority(syscall.PRIO_PROCESS, syscall.Gettid(), 10) }
