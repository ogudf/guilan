package protocol

import (
	"math"
	"testing"
)

func TestUUID(t *testing.T) {
	// What vanilla gives an offline "Notch".
	u := OfflineUUID("Notch")
	if got := u.String(); got != "b50ad385-829d-3141-a216-7e7d7539ba7f" {
		t.Fatal(got)
	}
	for _, s := range []string{u.String(), "b50ad385829d3141a2167e7d7539ba7f"} {
		if got, ok := ParseUUID(s); !ok || got != u {
			t.Error(s, got, ok)
		}
	}
	for _, s := range []string{"", "b50ad385", "zz0ad385829d3141a2167e7d7539ba7f"} {
		if _, ok := ParseUUID(s); ok {
			t.Error("accepted", s)
		}
	}
}

func TestBlockPos(t *testing.T) {
	p := BlockPos{1, 2, 3}
	for f, want := range map[Face]BlockPos{
		FaceBottom: {1, 1, 3}, FaceTop: {1, 3, 3}, FaceNorth: {1, 2, 2},
		FaceSouth: {1, 2, 4}, FaceWest: {0, 2, 3}, FaceEast: {2, 2, 3},
		-1: p, 6: p,
	} {
		if got := p.Offset(f); got != want {
			t.Error(f, got, want)
		}
	}
	if c := p.Center(); c != (Vec3{1.5, 2.5, 3.5}) || c.Block() != p {
		t.Error(c)
	}
	if got := (Vec3{-.5, 0, -1}).Block(); got != (BlockPos{-1, 0, -1}) {
		t.Error("negative coordinates round down:", got)
	}
}

func TestVec3(t *testing.T) {
	a, b := Vec3{3, 4, 0}, Vec3{1, 1, 1}
	if a.Add(b) != (Vec3{4, 5, 1}) || a.Sub(b) != (Vec3{2, 3, -1}) || a.Mul(2) != (Vec3{6, 8, 0}) ||
		a.Dot(b) != 7 || a.Len() != 5 || a.Distance(Vec3{}) != 5 {
		t.Fatal("arithmetic")
	}
	if a.Normalize().Len() != 1 || (Vec3{}).Normalize() != (Vec3{}) {
		t.Fatal(a.Normalize())
	}
}

func TestDirection(t *testing.T) {
	for _, c := range []struct {
		yaw, pitch float32
		want       Vec3
	}{
		{0, 0, Vec3{0, 0, 1}},
		{90, 0, Vec3{-1, 0, 0}},
		{0, 90, Vec3{0, -1, 0}},
	} {
		l := At(0, 0, 0)
		l.Yaw, l.Pitch = c.yaw, c.pitch
		if d := l.Direction().Distance(c.want); math.Abs(d) > 1e-9 {
			t.Error(c.yaw, c.pitch, l.Direction())
		}
	}
}
