package world

// The Anvil format of vanilla Minecraft: region files r.X.Z.mca. See DOC/MCA.md.

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// DataVersion is what SaveMCA writes: Minecraft 1.21.4. Newer versions upgrade
// the chunks themselves.
const DataVersion = 4189

const (
	sector         = 4096
	dvFlattened    = 1519 // 1.13
	dvVillage      = 1952 // 1.14 renames
	dvPadded       = 2529 // 1.16 snapshots: indices no longer span two longs
	dvWalls        = 2534 // 1.16 wall sides: none/low/tall
	dvCauldron     = 2724 // 1.17 water_cauldron
	mcaMaxFile     = 1 << 29
	mcaMaxChunk    = 1 << 24 // decompressed bytes of one chunk
	mcaMaxTotal    = 1 << 31 // decompressed bytes of one load
	mcaMaxSections = 1 << 15 // 16x16x16 sections holding blocks
	mcaMaxRegions  = 1024
	mcaMaxChunkPos = 30_000_000 / 16
	mcaNBTBudget   = 1 << 21
	spawnTag       = "guilanSpawn" // x, y, z, yaw, pitch; vanilla ignores it
)

// LoadInfo reports what LoadMCA could not keep.
type LoadInfo struct {
	Chunks       int      // chunks loaded
	Partial      int      // chunks skipped because vanilla had not finished them
	Unknown      int      // blocks of unknown kinds, replaced by stone
	UnknownNames []string // their names, sorted
	Clipped      int      // non air blocks outside y 0..255, dropped
}

type mcaLoader struct {
	w        *World
	info     LoadInfo
	unknown  map[string]bool
	total    int
	sections int
	spawn    []any // spawnTag of some chunk
}

// LoadMCA builds a world from a single region file, a world folder (with
// region/ and optionally level.dat) or a region folder. Invalid input fails as
// a whole; unknown blocks do not (see LoadInfo).
func LoadMCA(path string) (*World, LoadInfo, error) {
	l := &mcaLoader{w: New(), unknown: map[string]bool{}}
	level, err := l.load(path)
	if err != nil {
		return nil, LoadInfo{}, fmt.Errorf("mca: %w", err)
	}
	l.info.UnknownNames = slices.Sorted(maps.Keys(l.unknown))
	l.w.Spawn = l.findSpawn(level)
	return l.w, l.info, nil
}

// load returns the level.dat contents (Data), nil if there is none.
func (l *mcaLoader) load(path string) (protocol.Compound, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, l.region(path, false)
	}
	regions, worldDir := folders(path)
	if _, err := os.Stat(regions); errors.Is(err, fs.ErrNotExist) {
		regions, worldDir = path, "" // a folder of region files
	}
	entries, err := os.ReadDir(regions)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if _, _, ok := regionName(e.Name()); ok {
			files = append(files, filepath.Join(regions, e.Name()))
		}
	}
	if len(files) > mcaMaxRegions {
		return nil, errors.New("arquivos de região demais")
	}
	var level protocol.Compound
	if worldDir != "" {
		if level, err = readLevel(filepath.Join(worldDir, "level.dat")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	if len(files) == 0 && level == nil {
		return nil, fmt.Errorf("nenhum arquivo r.X.Z.mca em %s", regions)
	}
	for _, f := range files {
		if err := l.region(f, true); err != nil {
			return nil, err
		}
	}
	data, _ := level["Data"].(protocol.Compound)
	return data, nil
}

// folders locates the region folder of the overworld and the world folder.
func folders(path string) (regions, worldDir string) {
	path = filepath.Clean(path)
	// 26.1+ layout.
	if d := filepath.Join(path, "dimensions", "minecraft", "overworld", "region"); exists(d) {
		return d, path
	}
	if filepath.Base(path) == "region" {
		return path, filepath.Dir(path)
	}
	return filepath.Join(path, "region"), path
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// regionName parses "r.X.Z.mca".
func regionName(name string) (x, z int32, ok bool) {
	if n, err := fmt.Sscanf(name, "r.%d.%d.mca", &x, &z); n != 2 || err != nil {
		return 0, 0, false
	}
	return x, z, name == fmt.Sprintf("r.%d.%d.mca", x, z)
}

func readFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("%s: não é um arquivo comum ou é grande demais", path)
	}
	return io.ReadAll(io.LimitReader(f, limit))
}

func (l *mcaLoader) region(path string, inFolder bool) error {
	data, err := readFile(path, mcaMaxFile)
	if err != nil {
		return err
	}
	name := filepath.Base(path)
	rx, rz, named := regionName(name)
	if len(data) == 0 && inFolder {
		return nil // vanilla leaves empty region files behind
	}
	if len(data) < 2*sector {
		return fmt.Errorf("%s: truncado (sem cabeçalho)", name)
	}
	used := make([]bool, (len(data)+sector-1)/sector)
	for slot := range 1024 {
		loc := binary.BigEndian.Uint32(data[slot*4:])
		if loc == 0 {
			continue
		}
		fail := func(format string, a ...any) error {
			return fmt.Errorf("%s: chunk %d,%d: %w", name, slot&31, slot>>5, fmt.Errorf(format, a...))
		}
		off, count := int(loc>>8), int(loc&255)
		if off < 2 || count == 0 || off*sector+5 > len(data) {
			return fail("posição fora do arquivo (truncado?)")
		}
		length := int(binary.BigEndian.Uint32(data[off*sector:]))
		if length < 1 || length > count*sector-4 || off*sector+4+length > len(data) {
			return fail("tamanho inválido (truncado?)")
		}
		// Shared sectors would let a small file be decompressed many times.
		for i := off; i < off+count && i < len(used); i++ {
			if used[i] {
				return fail("setores sobrepostos")
			}
			used[i] = true
		}
		kind, body := data[off*sector+4], data[off*sector+5:off*sector+4+length]
		if kind&128 != 0 { // too big for the region: c.x.z.mcc next to it
			if !named {
				return fail("chunk externo exige o nome r.X.Z.mca")
			}
			mcc := fmt.Sprintf("c.%d.%d.mcc", int(rx)*32+slot&31, int(rz)*32+slot>>5)
			if body, err = readFile(filepath.Join(filepath.Dir(path), mcc), mcaMaxChunk); err != nil {
				return fail("%w", err)
			}
			kind &^= 128
		}
		raw, err := decompress(kind, body, mcaMaxChunk)
		if err != nil {
			return fail("%w", err)
		}
		if l.total += len(raw); l.total > mcaMaxTotal {
			return errors.New("mundo grande demais")
		}
		root, err := protocol.ReadNBT(raw, mcaNBTBudget)
		if err != nil {
			return fail("%w", err)
		}
		dv, _ := root["DataVersion"].(int32)
		c, keys := root, [2]string{"sections", "block_states"}
		if old, ok := root["Level"].(protocol.Compound); ok { // before 1.18
			c, keys = old, [2]string{"Sections", ""}
		}
		x, ok1 := c["xPos"].(int32)
		z, ok2 := c["zPos"].(int32)
		switch {
		case dv < dvFlattened:
			return fail("mundo anterior à 1.13 não é suportado")
		case !ok1 || !ok2 || int(x&31) != slot&31 || int(z&31) != slot>>5 ||
			named && (x>>5 != rx || z>>5 != rz) || max(x, -x, z, -z) > mcaMaxChunkPos:
			return fail("xPos/zPos ausentes ou incompatíveis com a posição no arquivo")
		}
		switch status, _ := c["Status"].(string); strings.TrimPrefix(status, "minecraft:") {
		case "", "full", "fullchunk", "postprocessed", "mobs_spawned":
		default:
			l.info.Partial++
			continue
		}
		if s, ok := root[spawnTag].([]any); ok {
			l.spawn = s
		}
		if err := l.chunk(ChunkPos{x, z}, dv, c[keys[0]], keys[1]); err != nil {
			return fail("%w", err)
		}
		l.info.Chunks++
	}
	return nil
}

func decompress(kind byte, b []byte, limit int) ([]byte, error) {
	var r io.Reader = bytes.NewReader(b)
	var err error
	switch kind {
	case 1:
		r, err = gzip.NewReader(r)
	case 2:
		r, err = zlib.NewReader(r)
	case 3:
	default:
		return nil, fmt.Errorf("compressão %d não suportada", kind)
	}
	if err != nil {
		return nil, fmt.Errorf("compressão inválida: %w", err)
	}
	out, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("compressão inválida: %w", err)
	}
	if len(out) > limit {
		return nil, errors.New("dados descomprimidos grandes demais")
	}
	return out, nil
}

// chunk adds the sections of a column. states is the key of the 1.18 block
// container, "" for the older layout with Palette and BlockStates.
func (l *mcaLoader) chunk(pos ChunkPos, dv int32, list any, states string) error {
	sections, _ := list.([]any)
	if len(sections) > 256 {
		return errors.New("seções demais")
	}
	if l.w.chunks[pos] != nil {
		return errors.New("chunk repetido")
	}
	col := &chunk{}
	var seen [256]bool
	for _, v := range sections {
		s, _ := v.(protocol.Compound)
		y, ok := s["Y"].(int8)
		if !ok || seen[uint8(y)] {
			return errors.New("seção sem Y ou repetida")
		}
		seen[uint8(y)] = true
		box, pk, dk := s, "Palette", "BlockStates"
		if states != "" {
			box, _ = s[states].(protocol.Compound)
			pk, dk = "palette", "data"
		}
		palette, _ := box[pk].([]any)
		if len(palette) == 0 {
			if _, numeric := s["Blocks"]; numeric {
				return errors.New("seção no formato anterior à 1.13")
			}
			continue // only light or biomes
		}
		if len(palette) > 4096 {
			return errors.New("paleta grande demais")
		}
		ids := make([]uint16, len(palette))
		unknown := make([]string, len(palette))
		for i, e := range palette {
			if ids[i], unknown[i], ok = blockState(e, dv); !ok {
				return errors.New("entrada de paleta sem nome")
			}
		}
		var indices [4096]uint16
		if len(palette) > 1 {
			data, _ := box[dk].([]int64)
			if err := unpack(&indices, data, len(palette), dv < dvPadded); err != nil {
				return err
			}
		}
		inRange := y >= 0 && int(y) < Height/16
		sec := &protocol.ChunkSection{}
		for i, n := range indices {
			state := ids[n]
			if !inRange {
				if state != 0 {
					l.info.Clipped++
				}
				continue
			}
			if unknown[n] != "" {
				l.info.Unknown++
				l.unknown[unknown[n]] = true
			}
			sec.Blocks[i] = state
			if state != 0 {
				sec.NonAir++
			}
		}
		if sec.NonAir > 0 {
			if l.sections++; l.sections > mcaMaxSections {
				return errors.New("mundo grande demais (seções)")
			}
			col.sections[y] = sec
		}
	}
	l.w.chunks[pos] = col
	return nil
}

// blockState resolves a palette entry. unknown is the name of a block the
// guilan lacks (state is then stone). Unknown properties keep their default.
//
// Up to 1.21 an entry is {Name, Properties}. 26.x writes the plain name for a
// default state and {id, properties} otherwise, wrapping each as {"": entry} in
// a list that mixes both.
func blockState(entry any, dv int32) (state uint16, unknown string, ok bool) {
	if m, is := entry.(protocol.Compound); is && len(m) == 1 && m[""] != nil {
		entry = m[""]
	}
	full, _ := entry.(string)
	var props protocol.Compound
	short := true // the 26.x forms, where omitted means vanilla's default
	if e, is := entry.(protocol.Compound); is {
		if full, is = e["Name"].(string); is {
			short = false
			props, _ = e["Properties"].(protocol.Compound)
		} else {
			full, _ = e["id"].(string)
			props, _ = e["properties"].(protocol.Compound)
		}
	}
	if full == "" {
		return 0, "", false
	}
	name := strings.TrimPrefix(full, "minecraft:")
	switch {
	case name == "short_grass":
		name = "grass"
	case name == "iron_chain":
		name = "chain"
	case name == "grass_path":
		name = "dirt_path"
	case name == "cauldron" && dv < dvCauldron && props["level"] != nil && props["level"] != "0":
		name = "water_cauldron"
	case dv < dvVillage && name == "stone_slab":
		name = "smooth_stone_slab"
	case dv < dvVillage && name == "sign":
		name = "oak_sign"
	case dv < dvVillage && name == "wall_sign":
		name = "oak_wall_sign"
	}
	state, found := mcdata.LookupState(name)
	if !found || int(state) >= mcdata.States() {
		if len(full) > 100 {
			full = full[:100]
		}
		return mcdata.State("stone"), full, true
	}
	// 26.x turned standing signs and banners around by default.
	if short && (strings.HasSuffix(name, "_sign") || strings.HasSuffix(name, "_banner")) &&
		!strings.Contains(name, "wall_") && !strings.Contains(name, "hanging_") {
		state = mcdata.With(state, "rotation", "8")
	}
	for k, v := range props {
		s, _ := v.(string)
		if dv < dvWalls && strings.HasSuffix(name, "_wall") && k != "up" && k != "waterlogged" {
			switch s {
			case "true":
				s = "low"
			case "false":
				s = "none"
			}
		}
		state = mcdata.With(state, k, s)
	}
	return state, "", true
}

func paletteBits(n int) int { return max(4, bits.Len(uint(n-1))) }

func unpack(out *[4096]uint16, data []int64, palette int, spanning bool) error {
	b := paletteBits(palette)
	per := 64 / b
	want := (4096 + per - 1) / per
	if spanning {
		want = (4096*b + 63) / 64
	}
	if len(data) != want {
		return errors.New("tamanho dos blocos não bate com a paleta")
	}
	for i := range out {
		word, bit := i/per, i%per*b
		if spanning {
			word, bit = i*b/64, i*b%64
		}
		v := uint64(data[word]) >> bit
		if bit+b > 64 {
			v |= uint64(data[word+1]) << (64 - bit)
		}
		v &= 1<<b - 1
		if v >= uint64(palette) {
			return errors.New("índice fora da paleta")
		}
		out[i] = uint16(v)
	}
	return nil
}

// findSpawn takes level.dat, then the chunk tag, then the ground near 0,0.
func (l *mcaLoader) findSpawn(data protocol.Compound) protocol.Location {
	valid := func(x, y, z, yaw, pitch float64) (protocol.Location, bool) {
		loc := protocol.Location{Vec3: protocol.Vec3{X: x, Y: y, Z: z}, Yaw: float32(yaw), Pitch: float32(pitch)}
		ok := math.Abs(x) <= 3e7 && math.Abs(z) <= 3e7 && y >= 0 && y <= Height+64 &&
			math.Abs(yaw) <= 3e7 && math.Abs(pitch) <= 3e7
		return loc, ok
	}
	tag := data[spawnTag]
	if data == nil { // no level.dat: the copy in the chunks
		tag = l.spawn
	}
	if s, _ := tag.([]any); len(s) == 5 {
		var v [5]float64
		ok := true
		for i := range v {
			var is bool
			v[i], is = s[i].(float64)
			ok = ok && is
		}
		if loc, good := valid(v[0], v[1], v[2], v[3], v[4]); ok && good {
			return loc
		}
	}
	if sp, ok := data["spawn"].(protocol.Compound); ok { // 1.21.9+
		if p, ok := sp["pos"].([]int32); ok && len(p) == 3 {
			yaw, _ := sp["yaw"].(float32)
			pitch, _ := sp["pitch"].(float32)
			if loc, ok := valid(float64(p[0])+.5, float64(p[1]), float64(p[2])+.5, float64(yaw), float64(pitch)); ok {
				return loc
			}
		}
	}
	x, ok1 := data["SpawnX"].(int32)
	y, ok2 := data["SpawnY"].(int32)
	z, ok3 := data["SpawnZ"].(int32)
	if yaw, _ := data["SpawnAngle"].(float32); ok1 && ok2 && ok3 {
		if loc, ok := valid(float64(x)+.5, float64(y), float64(z)+.5, float64(yaw), 0); ok {
			return loc
		}
	}
	if len(l.w.chunks) == 0 {
		return protocol.At(0.5, 65, 0.5)
	}
	d := func(p ChunkPos) int64 { return int64(p.X)*int64(p.X) + int64(p.Z)*int64(p.Z) }
	best := slices.MinFunc(slices.Collect(maps.Keys(l.w.chunks)), func(a, b ChunkPos) int {
		return int(d(a)-d(b))*4 + int(max(-1, min(1, a.X-b.X)))*2 + int(max(-1, min(1, a.Z-b.Z)))
	})
	at := protocol.BlockPos{X: best.X*16 + 8, Y: Height - 1, Z: best.Z*16 + 8}
	for at.Y >= 0 && l.w.Block(at) == 0 {
		at.Y--
	}
	return protocol.At(float64(at.X)+.5, float64(at.Y+1), float64(at.Z)+.5)
}

// SaveMCA writes the world. A path ending in ".mca" gets a single region file,
// which requires every block to be in one region (512x512); any other path is
// a world folder (region/ and level.dat). The previous file is replaced only
// when the new one is complete; a previous region folder is kept as region.old.
// The world must not change meanwhile: save a Clone of a live one.
func (w *World) SaveMCA(path string) error {
	err := w.saveMCA(path)
	if err != nil {
		return fmt.Errorf("mca: %w", err)
	}
	return nil
}

func (w *World) saveMCA(path string) error {
	s := w.Spawn
	spawn := []any{s.X, s.Y, s.Z, float64(s.Yaw), float64(s.Pitch)}
	for _, v := range spawn {
		if !(math.Abs(v.(float64)) <= 3e7) {
			return errors.New("spawn inválido")
		}
	}
	regions := map[ChunkPos][]ChunkPos{}
	sections := 0
	for p, c := range w.chunks {
		used := false
		for _, sec := range c.sections {
			if sec != nil && sec.NonAir > 0 {
				sections++
				used = true
			}
		}
		if !used {
			continue
		}
		if max(p.X, -p.X, p.Z, -p.Z) > mcaMaxChunkPos {
			return errors.New("bloco fora dos limites do mundo")
		}
		r := ChunkPos{p.X >> 5, p.Z >> 5}
		regions[r] = append(regions[r], p)
	}
	if sections > mcaMaxSections || len(regions) > mcaMaxRegions {
		return errors.New("mundo grande demais")
	}

	if strings.HasSuffix(path, ".mca") {
		r, named := ChunkPos{}, false
		r.X, r.Z, named = regionName(filepath.Base(path))
		if len(regions) > 1 {
			return fmt.Errorf("o mundo ocupa %d regiões e não cabe num único .mca; salve numa pasta", len(regions))
		}
		for k := range regions {
			if named && k != r {
				return fmt.Errorf("os blocos pertencem a r.%d.%d.mca", k.X, k.Z)
			}
			r = k
		}
		data, err := w.encodeRegion(regions[r], spawn)
		if err != nil {
			return err
		}
		return writeFile(path, data)
	}

	dir, worldDir := folders(path)
	level, err := levelFor(filepath.Join(worldDir, "level.dat"), s, spawn, filepath.Base(worldDir))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	old := dir + ".old"
	for _, d := range []string{dir, old} { // never remove anything but region data
		entries, err := os.ReadDir(d)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		for _, e := range entries {
			if ext := filepath.Ext(e.Name()); e.IsDir() || ext != ".mca" && ext != ".mcc" {
				return fmt.Errorf("%s contém %q, que não é arquivo de região", d, e.Name())
			}
		}
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".mca-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp) // no-op after the rename
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	for r, chunks := range regions {
		data, err := w.encodeRegion(chunks, spawn)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(tmp, fmt.Sprintf("r.%d.%d.mca", r.X, r.Z)), data); err != nil {
			return err
		}
	}
	if exists(dir) {
		if err := os.RemoveAll(old); err != nil {
			return err
		}
		if err := os.Rename(dir, old); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, dir); err != nil {
		return err
	}
	levelPath := filepath.Join(worldDir, "level.dat")
	if prev, err := os.ReadFile(levelPath); err == nil {
		if err := writeFile(levelPath+"_old", prev); err != nil {
			return err
		}
	}
	return writeFile(levelPath, level)
}

func writeFile(path string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".mca-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Chmod(0o644); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// encodeRegion builds a region file holding chunks, all of the same region.
func (w *World) encodeRegion(chunks []ChunkPos, spawn []any) ([]byte, error) {
	slot := func(p ChunkPos) int { return int(p.Z&31)<<5 | int(p.X&31) }
	slices.SortFunc(chunks, func(a, b ChunkPos) int { return slot(a) - slot(b) })
	out := make([]byte, 2*sector)
	now := uint32(time.Now().Unix())
	entries := map[uint16]protocol.Compound{}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	for _, p := range chunks {
		var sections []any
		for y, sec := range w.chunks[p].sections {
			if sec == nil || sec.NonAir == 0 {
				continue
			}
			states, err := encodeSection(&sec.Blocks, entries)
			if err != nil {
				return nil, err
			}
			sections = append(sections, protocol.Compound{
				"Y": int8(y), "block_states": states,
				"biomes": protocol.Compound{"palette": []any{"minecraft:plains"}},
			})
		}
		var nbt protocol.Writer
		nbt.NBT(protocol.Compound{
			"DataVersion": int32(DataVersion), "Status": "minecraft:full",
			"xPos": p.X, "yPos": int32(-4), "zPos": p.Z,
			"LastUpdate": int64(0), "InhabitedTime": int64(0),
			"sections": sections, "block_entities": []any{}, spawnTag: spawn,
		})
		z.Reset()
		zw.Reset(&z)
		zw.Write(nbt.B) // writes to a buffer cannot fail
		zw.Close()
		n := (z.Len() + 5 + sector - 1) / sector
		if n > 255 {
			return nil, errors.New("chunk grande demais")
		}
		off := len(out) / sector
		binary.BigEndian.PutUint32(out[slot(p)*4:], uint32(off<<8|n))
		binary.BigEndian.PutUint32(out[sector+slot(p)*4:], now)
		out = binary.BigEndian.AppendUint32(out, uint32(z.Len()+1))
		out = append(append(out, 2), z.Bytes()...)
		out = append(out, make([]byte, (off+n)*sector-len(out))...)
	}
	return out, nil
}

// paletteEntry names a state as DataVersion knows it.
func paletteEntry(state uint16) (protocol.Compound, error) {
	if int(state) >= mcdata.States() {
		return nil, fmt.Errorf("estado de bloco %d inválido", state)
	}
	name, props, has := strings.Cut(mcdata.Spec(state), "[")
	if name == "grass" {
		name = "short_grass" // renamed in 1.20.3
	}
	e := protocol.Compound{"Name": "minecraft:" + name}
	if has {
		m := protocol.Compound{}
		for _, kv := range strings.Split(strings.TrimSuffix(props, "]"), ",") {
			k, v, _ := strings.Cut(kv, "=")
			m[k] = v
		}
		e["Properties"] = m
	}
	return e, nil
}

func encodeSection(blocks *[4096]uint16, cache map[uint16]protocol.Compound) (protocol.Compound, error) {
	var palette []any
	var indices [4096]uint16
	index := map[uint16]uint16{}
	for i, state := range blocks {
		n, ok := index[state]
		if !ok {
			e := cache[state]
			if e == nil {
				var err error
				if e, err = paletteEntry(state); err != nil {
					return nil, err
				}
				cache[state] = e
			}
			n = uint16(len(palette))
			index[state] = n
			palette = append(palette, e)
		}
		indices[i] = n
	}
	c := protocol.Compound{"palette": palette}
	if len(palette) > 1 {
		b := paletteBits(len(palette))
		per := 64 / b
		data := make([]int64, (4096+per-1)/per)
		for i, v := range indices {
			data[i/per] |= int64(uint64(v) << (i % per * b))
		}
		c["data"] = data
	}
	return c, nil
}

func readLevel(path string) (protocol.Compound, error) {
	b, err := readFile(path, 1<<24)
	if err != nil {
		return nil, err
	}
	raw, err := decompress(1, b, mcaMaxChunk)
	if err != nil {
		return nil, fmt.Errorf("level.dat: %w", err)
	}
	c, err := protocol.ReadNBT(raw, mcaNBTBudget)
	if err != nil {
		return nil, fmt.Errorf("level.dat: %w", err)
	}
	return c, nil
}

// levelFor is the level.dat to write: the existing one with the new spawn, or
// one for an otherwise empty (void) world.
func levelFor(path string, at protocol.Location, spawn []any, name string) ([]byte, error) {
	root, err := readLevel(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		root = protocol.Compound{"Data": newLevel(name)}
	case err != nil:
		return nil, err
	}
	data, ok := root["Data"].(protocol.Compound)
	if !ok {
		return nil, errors.New("level.dat sem Data")
	}
	b := at.Block()
	data["SpawnX"], data["SpawnY"], data["SpawnZ"], data["SpawnAngle"] = b.X, b.Y, b.Z, at.Yaw
	if sp, ok := data["spawn"].(protocol.Compound); ok {
		sp["pos"], sp["yaw"], sp["pitch"] = []int32{b.X, b.Y, b.Z}, at.Yaw, at.Pitch
	}
	data[spawnTag] = spawn
	var w protocol.Writer
	w.NBT(root)
	var z bytes.Buffer
	zw := gzip.NewWriter(&z)
	zw.Write(w.B)
	zw.Close()
	return z.Bytes(), nil
}

func newLevel(name string) protocol.Compound {
	noise := func(kind, settings string, biomes protocol.Compound) protocol.Compound {
		return protocol.Compound{"type": kind, "generator": protocol.Compound{
			"type": "minecraft:noise", "settings": settings, "biome_source": biomes}}
	}
	return protocol.Compound{
		"version": int32(19133), "DataVersion": int32(DataVersion),
		"Version":   protocol.Compound{"Id": int32(DataVersion), "Name": "1.21.4", "Series": "main", "Snapshot": int8(0)},
		"LevelName": name, "GameType": int32(1), "allowCommands": int8(1), "Difficulty": int8(0),
		"initialized": int8(1), "LastPlayed": time.Now().UnixMilli(),
		"WorldGenSettings": protocol.Compound{
			"seed": int64(0), "generate_features": int8(0), "bonus_chest": int8(0),
			"dimensions": protocol.Compound{
				"minecraft:overworld": protocol.Compound{"type": "minecraft:overworld", "generator": protocol.Compound{
					"type": "minecraft:flat", "settings": protocol.Compound{
						"layers": []any{}, "biome": "minecraft:the_void", "features": int8(0), "lakes": int8(0),
						"structure_overrides": []any{}}}},
				"minecraft:the_nether": noise("minecraft:the_nether", "minecraft:nether",
					protocol.Compound{"type": "minecraft:multi_noise", "preset": "minecraft:nether"}),
				"minecraft:the_end": noise("minecraft:the_end", "minecraft:end",
					protocol.Compound{"type": "minecraft:the_end"}),
			},
		},
	}
}
