//go:build !linux

package mcnet

import "testing"

func TestLowerPriorityDoesNothing(t *testing.T) { lowerPriority() }
