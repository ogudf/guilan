package protocol

import (
	"crypto/md5"
	"encoding/hex"
	"math"
	"strings"
)

// UUID is a 128 bit identifier.
type UUID [16]byte

// String returns the dashed form.
func (u UUID) String() string {
	h := hex.EncodeToString(u[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// ParseUUID accepts dashed or undashed hex.
func ParseUUID(s string) (u UUID, ok bool) {
	b, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	if err != nil || len(b) != 16 {
		return u, false
	}
	copy(u[:], b)
	return u, true
}

// OfflineUUID is the UUID vanilla derives for offline mode players.
func OfflineUUID(name string) UUID {
	u := UUID(md5.Sum([]byte("OfflinePlayer:" + name)))
	u[6] = u[6]&0x0f | 0x30
	u[8] = u[8]&0x3f | 0x80
	return u
}

// BlockPos is an integer block position.
type BlockPos struct{ X, Y, Z int32 }

// Add offsets the position.
func (p BlockPos) Add(dx, dy, dz int32) BlockPos { return BlockPos{p.X + dx, p.Y + dy, p.Z + dz} }

// Offset returns the neighbour through face f.
func (p BlockPos) Offset(f Face) BlockPos {
	d := [6][3]int32{{0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}, {-1, 0, 0}, {1, 0, 0}}
	if f < 0 || f > 5 {
		return p
	}
	return p.Add(d[f][0], d[f][1], d[f][2])
}

// Center is the middle of the block.
func (p BlockPos) Center() Vec3 {
	return Vec3{float64(p.X) + .5, float64(p.Y) + .5, float64(p.Z) + .5}
}

// Vec3 is a position, offset or velocity (blocks, or blocks/tick).
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3         { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3         { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(s float64) Vec3      { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64      { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Len() float64            { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Distance(b Vec3) float64 { return a.Sub(b).Len() }

// Normalize returns the unit vector, or zero.
func (a Vec3) Normalize() Vec3 {
	if l := a.Len(); l > 0 {
		return a.Mul(1 / l)
	}
	return Vec3{}
}

// Block returns the block containing the point.
func (a Vec3) Block() BlockPos {
	return BlockPos{int32(math.Floor(a.X)), int32(math.Floor(a.Y)), int32(math.Floor(a.Z))}
}

// Location is a position plus view angles in degrees.
type Location struct {
	Vec3
	Yaw, Pitch float32
}

// At builds a Location looking south.
func At(x, y, z float64) Location { return Location{Vec3: Vec3{x, y, z}} }

// Direction is the unit view vector.
func (l Location) Direction() Vec3 {
	y, p := float64(l.Yaw)*math.Pi/180, float64(l.Pitch)*math.Pi/180
	return Vec3{-math.Sin(y) * math.Cos(p), -math.Sin(p), math.Cos(y) * math.Cos(p)}
}

// Face of a block.
type Face int32

const (
	FaceBottom Face = iota
	FaceTop
	FaceNorth
	FaceSouth
	FaceWest
	FaceEast
)

// Hand used in an interaction.
type Hand int32

const (
	MainHand Hand = iota
	OffHand
)

// GameMode values.
type GameMode int8

const (
	Survival GameMode = iota
	Creative
	Adventure
	Spectator
)

// State of a connection.
type State int

const (
	StateHandshake State = iota
	StateStatus
	StateLogin
	StateConfig // 1.20.2+
	StatePlay
)
