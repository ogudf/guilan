package server

import (
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// diodeSides is what reaches the sides of a repeater or comparator.
func (w *World) diodeSides(p protocol.BlockPos, s uint16) int {
	right := faceOf(s).clockwise()
	only := mcdata.BlockName(s) == "repeater"
	return max(w.controlSignal(right.from(p), right, only), w.controlSignal(right.opposite().from(p), right.opposite(), only))
}

func (w *World) locked(p protocol.BlockPos, s uint16) bool { return w.diodeSides(p, s) > 0 }

func (w *World) diodeInput(p protocol.BlockPos, s uint16) int {
	d := faceOf(s)
	n := d.from(p)
	in := w.signalAt(n, d)
	if in >= maxPower {
		return in
	}
	if b := w.Block(n); mcdata.BlockName(b) == "redstone_wire" {
		in = max(in, prop(b, "power"))
	}
	return in
}

func analog(name string) bool {
	switch name {
	case "cake", "composter", "cauldron", "water_cauldron", "lava_cauldron", "powder_snow_cauldron", "end_portal_frame",
		"respawn_anchor", "beehive", "bee_nest", "chest", "trapped_chest", "barrel", "furnace", "blast_furnace",
		"smoker", "hopper", "dispenser", "dropper", "crafter", "brewing_stand", "jukebox", "lectern",
		"chiseled_bookshelf", "decorated_pot", "detector_rail", "command_block", "chain_command_block",
		"repeating_command_block", "sculk_sensor", "calibrated_sculk_sensor":
		return true
	}
	return strings.HasSuffix(name, "shulker_box") || strings.HasSuffix(name, "copper_bulb") ||
		strings.HasSuffix(name, "copper_chest") || strings.HasSuffix(name, "_shelf") ||
		strings.HasSuffix(name, "copper_golem_statue") || strings.HasSuffix(name, "candle_cake")
}

// reading is what a comparator gets from the block at p, if it measures it.
func (w *World) reading(p protocol.BlockPos) (int, bool) {
	ev := &ComparatorEvent{World: w, Pos: p}
	s := w.Block(p)
	name := mcdata.BlockName(s)
	switch {
	case name == "cake":
		ev.Signal, ev.Found = (7-prop(s, "bites"))*2, true
	case strings.HasSuffix(name, "candle_cake"):
		ev.Signal, ev.Found = 14, true
	case name == "composter", name == "water_cauldron", name == "powder_snow_cauldron":
		ev.Signal, ev.Found = prop(s, "level"), true
	case name == "lava_cauldron":
		ev.Signal, ev.Found = 3, true
	case name == "cauldron":
		ev.Found = true
	case name == "end_portal_frame":
		ev.Found = true
		if is(s, "eye") {
			ev.Signal = maxPower
		}
	case name == "respawn_anchor":
		ev.Signal, ev.Found = prop(s, "charges")*maxPower/4, true
	case name == "beehive" || name == "bee_nest":
		ev.Signal, ev.Found = prop(s, "honey_level"), true
	case strings.HasSuffix(name, "copper_bulb"):
		ev.Found = true
		if is(s, "lit") {
			ev.Signal = maxPower
		}
	case strings.HasSuffix(name, "sculk_sensor"):
		ev.Found = true
		if mcdata.Property(s, "sculk_sensor_phase") == "active" {
			ev.Signal = w.redstoneState().sculk[p]
		}
	}
	ask(&w.s.Hooks.ComparatorSignal, ev)
	if ev.Cancelled {
		return 0, false
	}
	return max(0, min(maxPower, ev.Signal)), ev.Found || analog(name)
}

func (w *World) comparatorInput(p protocol.BlockPos, s uint16) int {
	in := w.diodeInput(p, s)
	d := faceOf(s)
	n := d.from(p)
	if signal, ok := w.reading(n); ok {
		return signal
	}
	if in < maxPower && conducts(w.Block(n)) {
		if signal, ok := w.reading(d.from(n)); ok {
			return signal
		}
	}
	return in
}

// comparatorOutput is the strength and whether the comparator lights.
func (w *World) comparatorOutput(p protocol.BlockPos, s uint16) (int, bool) {
	in := w.comparatorInput(p, s)
	if in == 0 {
		return 0, false
	}
	side := w.diodeSides(p, s)
	subtract := mcdata.Property(s, "mode") == "subtract"
	on := in > side || in == side && !subtract
	switch {
	case side > in:
		return 0, on
	case subtract:
		return in - side, on
	}
	return in, on
}

func (w *World) prioritized(p protocol.BlockPos, s uint16) bool {
	d := faceOf(s).opposite()
	o := w.Block(d.from(p))
	return isDiode(mcdata.BlockName(o)) && faceOf(o) != d
}

func diodeDelay(s uint16, name string) int {
	if name == "repeater" {
		return 2 * max(1, prop(s, "delay"))
	}
	return 2
}

func (w *World) checkDiode(p protocol.BlockPos, s uint16, name string) {
	if w.willTick(p, name) {
		return
	}
	priority := priorityNormal
	if name == "comparator" {
		out, on := w.comparatorOutput(p, s)
		if out == w.redstoneState().outputs[p] && on == is(s, "powered") {
			return
		}
		if w.prioritized(p, s) {
			priority = priorityHigh
		}
	} else {
		if w.locked(p, s) {
			return
		}
		on := is(s, "powered")
		if on == (w.diodeInput(p, s) > 0) {
			return
		}
		switch {
		case w.prioritized(p, s):
			priority = priorityExtremelyHigh
		case on:
			priority = priorityVeryHigh
		default:
			priority = priorityHigh
		}
	}
	w.schedule(p, name, diodeDelay(s, name), priority)
}

func (w *World) updateFront(p protocol.BlockPos, s uint16, name string) {
	d := faceOf(s)
	front := d.opposite().from(p)
	w.neighborChangedAt(front, name)
	w.updateNeighborsExcept(front, name, &d)
}

func (w *World) refreshComparator(p protocol.BlockPos, s uint16) {
	out, on := w.comparatorOutput(p, s)
	r := w.redstoneState()
	old := r.outputs[p]
	r.outputs[p] = out
	if old == out && mcdata.Property(s, "mode") == "subtract" {
		return
	}
	if on != is(s, "powered") {
		w.change(p, with(s, "powered", on), updateClients)
	}
	w.updateFront(p, s, "comparator")
}

// torchInput is the power into the block a torch hangs on.
func (w *World) torchInput(p protocol.BlockPos, s uint16) bool {
	d := down
	if mcdata.BlockName(s) == "redstone_wall_torch" {
		d = faceOf(s).opposite()
	}
	return w.signalAt(d.from(p), d) > 0
}

// burnsOut counts the recent times torches went off; a torch doing it too
// often stays off for a while.
func (w *World) burnsOut(p protocol.BlockPos, add bool) bool {
	r := w.redstoneState()
	if add {
		r.toggles = append(r.toggles, torchToggle{p, w.Age()})
	}
	n := 0
	for _, t := range r.toggles {
		if t.pos == p {
			n++
		}
	}
	return n >= 8
}

func (w *World) tickTorch(p protocol.BlockPos, s uint16) {
	input := w.torchInput(p, s)
	r := w.redstoneState()
	for len(r.toggles) > 0 && w.Age()-r.toggles[0].at > 60 {
		r.toggles = r.toggles[1:]
	}
	if is(s, "lit") {
		if input && w.change(p, with(s, "lit", false), updateAll) && w.burnsOut(p, true) {
			w.Sound("block.redstone_torch.burnout", p.Center(), .5, 2.6)
			w.schedule(p, mcdata.BlockName(w.Block(p)), 160, priorityNormal)
		}
	} else if !input && !w.burnsOut(p, false) {
		w.change(p, with(s, "lit", true), updateAll)
	}
}

// otherHalf is the rest of a door.
func (w *World) otherHalf(p protocol.BlockPos, s uint16) (protocol.BlockPos, uint16, bool) {
	o := p.Add(0, 1, 0)
	if mcdata.Property(s, "half") == "upper" {
		o = p.Add(0, -1, 0)
	}
	other := w.Block(o)
	return o, other, mcdata.BlockName(other) == mcdata.BlockName(s)
}

// updateConnected updates around a lever or button and its support.
func (w *World) updateConnected(p protocol.BlockPos, s uint16, name string) {
	w.updateNeighborsAt(p, name)
	w.updateNeighborsAt(connected(s).opposite().from(p), name)
}

func (w *World) updateAndBelow(p protocol.BlockPos, name string) {
	w.updateNeighborsAt(p, name)
	w.updateNeighborsAt(down.from(p), name)
}

// onPlace is what a state does on arriving at p, where old was.
func (w *World) onPlace(p protocol.BlockPos, s uint16, name string, old uint16, moved bool) {
	same := old != 0 && mcdata.BlockName(old) == name
	switch {
	case name == "redstone_wire":
		if !same {
			w.updateWire(p, s)
			w.updateNeighborsAt(down.from(p), name)
			w.updateNeighborsAt(up.from(p), name)
			w.updateWireNeighbours(p)
		}
	case isTorch(name):
		for _, d := range directions {
			w.updateNeighborsAt(d.from(p), name)
		}
	case isDiode(name):
		w.updateFront(p, s, name)
	case name == "observer":
		if !same && is(s, "powered") && !w.hasTick(p, name) {
			off := with(s, "powered", false)
			w.setState(p, off, updateClients|updateKnownShape)
			w.updateFront(p, off, name)
		}
	case name == "piston" || name == "sticky_piston":
		if !same {
			w.checkPiston(p, w.Block(p), name)
		}
	case name == "tnt":
		if !same && w.powered(p) {
			w.prime(p)
		}
	case strings.HasSuffix(name, "copper_bulb"):
		if !same {
			w.checkBulb(p, s)
		}
	case name == "target":
		if !same && prop(s, "power") > 0 && !w.hasTick(p, name) {
			w.setState(p, withInt(s, "power", 0), updateClients|updateKnownShape)
		}
	case strings.HasSuffix(name, "sculk_sensor"):
		if !same {
			w.redstoneState().sensors[p] = true
		}
		if !same && prop(s, "power") > 0 && !w.hasTick(p, name) {
			w.setState(p, withInt(s, "power", 0), updateClients|updateKnownShape)
		}
	case strings.HasSuffix(name, "lightning_rod"):
		if !same && is(s, "powered") {
			w.schedule(p, name, 8, priorityNormal)
		}
	case name == "tripwire":
		if !same {
			w.updateTripwireHooks(p, s)
		}
	case name == "daylight_detector":
		w.redstoneState().detectors[p] = true
	case isRail(name):
		if !same {
			w.placeRail(p, s, name, moved)
		}
	}
}

// onRemove is what a state leaving p does.
func (w *World) onRemove(p protocol.BlockPos, s uint16, name string, moved bool) {
	if name == "observer" {
		if is(s, "powered") && w.hasTick(p, name) {
			w.updateFront(p, with(s, "powered", false), name)
		}
		return
	}
	if name == "piston_head" {
		d := faceOf(s)
		if b := d.opposite().from(p); fittingBase(s, w.Block(b)) {
			w.destroy(b, updateAll)
		}
		return
	}
	if analog(name) && mcdata.BlockName(w.Block(p)) != name {
		w.updateOutputSignal(p, name)
	}
	if moved {
		return
	}
	switch {
	case name == "redstone_wire":
		for _, d := range directions {
			w.updateNeighborsAt(d.from(p), name)
		}
		w.updateWire(p, s)
		w.updateWireNeighbours(p)
	case isTorch(name):
		for _, d := range directions {
			w.updateNeighborsAt(d.from(p), name)
		}
	case isDiode(name):
		w.updateFront(p, s, name)
	case name == "lever" || isButton(name):
		if is(s, "powered") {
			w.updateConnected(p, s, name)
		}
	case isPlate(name):
		if w.ownSignal(p, s, name) > 0 {
			w.updateAndBelow(p, name)
		}
	case name == "lectern":
		if is(s, "powered") {
			w.updateNeighborsAt(down.from(p), name)
		}
	case strings.HasSuffix(name, "lightning_rod"):
		if is(s, "powered") {
			w.updateNeighborsAt(p, name)
			w.updateNeighborsAt(faceOf(s).opposite().from(p), name)
		}
	case strings.HasSuffix(name, "sculk_sensor"):
		if mcdata.Property(s, "sculk_sensor_phase") == "active" {
			w.updateAndBelow(p, name)
		}
	case name == "tripwire":
		w.updateTripwireHooks(p, with(s, "powered", true))
	case name == "tripwire_hook":
		w.removeHook(p, s)
	case isRail(name):
		w.removeRail(p, s, name)
	}
}

// neighborChanged is the block at p hearing that a block of source changed by
// it.
func (w *World) neighborChanged(p protocol.BlockPos, s uint16, source string) {
	if s == 0 || w.Block(p) != s {
		return
	}
	name := mcdata.BlockName(s)
	switch {
	case name == "daylight_detector":
		w.redstoneState().detectors[p] = true
	case name == "redstone_wire":
		if w.holdsRigid(down.from(p)) {
			w.updateWire(p, s)
		} else {
			w.destroy(p, updateAll)
		}
	case isDiode(name):
		if w.holdsRigid(down.from(p)) {
			w.checkDiode(p, s, name)
			return
		}
		w.destroy(p, updateAll)
		for _, d := range directions {
			w.updateNeighborsAt(d.from(p), name)
		}
	case isTorch(name):
		if is(s, "lit") == w.torchInput(p, s) && !w.willTick(p, name) {
			w.schedule(p, name, 2, priorityNormal)
		}
	case name == "redstone_lamp":
		if lit := is(s, "lit"); lit != w.powered(p) {
			if lit {
				w.schedule(p, name, 4, priorityNormal)
			} else {
				w.change(p, with(s, "lit", true), updateClients)
			}
		}
	case name == "piston" || name == "sticky_piston":
		w.checkPiston(p, s, name)
	case name == "piston_head":
		d := faceOf(s).opposite()
		if w.headSurvives(p, s) {
			w.neighborChangedAt(d.from(p), source)
		}
	case isDoor(name):
		other, _, _ := w.otherHalf(p, s)
		on := w.powered(p) || w.powered(other)
		if source != name && on != is(s, "powered") {
			if on != is(s, "open") {
				w.doorSound(p, name, on)
			}
			w.change(p, with(with(s, "powered", on), "open", on), updateClients)
		}
	case strings.HasSuffix(name, "_trapdoor") || strings.HasSuffix(name, "_fence_gate"):
		if on := w.powered(p); on != is(s, "powered") {
			if on != is(s, "open") {
				w.doorSound(p, name, on)
			}
			w.change(p, with(with(s, "powered", on), "open", on), updateClients)
		}
	case name == "note_block":
		if on := w.powered(p); on != is(s, "powered") {
			if on {
				w.playNote(p, s)
			}
			w.change(p, with(s, "powered", on), updateAll)
		}
	case name == "bell":
		if on := w.powered(p); on != is(s, "powered") {
			if on {
				w.ring(p, s)
			}
			w.change(p, with(s, "powered", on), updateAll)
		}
	case strings.HasSuffix(name, "copper_bulb"):
		w.checkBulb(p, s)
	case strings.HasSuffix(name, "_shelf"):
		if on := w.powered(p); on != is(s, "powered") {
			n := with(s, "powered", on)
			sound := "block.shelf.activate"
			if !on {
				n = mcdata.With(n, "side_chain", "unconnected")
				sound = "block.shelf.deactivate"
			}
			w.Sound(sound, p.Center(), 1, 1)
			w.change(p, n, updateAll)
		}
	case name == "tnt":
		if w.powered(p) {
			w.prime(p)
		}
	case name == "dispenser" || name == "dropper":
		on := w.powered(p) || w.powered(up.from(p))
		if on && !is(s, "triggered") {
			w.schedule(p, name, 4, priorityNormal)
			w.change(p, with(s, "triggered", true), updateClients)
		} else if !on && is(s, "triggered") {
			w.change(p, with(s, "triggered", false), updateClients)
		}
	case name == "crafter":
		on := w.powered(p)
		if on && !is(s, "triggered") {
			w.schedule(p, name, 4, priorityNormal)
			w.change(p, with(s, "triggered", true), updateClients)
		} else if !on && is(s, "triggered") {
			w.change(p, with(with(s, "triggered", false), "crafting", false), updateClients)
		}
	case name == "hopper":
		if enabled := !w.powered(p); enabled != is(s, "enabled") {
			w.change(p, with(s, "enabled", enabled), updateClients)
		}
	case isRail(name):
		w.railChanged(p, s, name, source)
	}
}

// tickBlock runs a scheduled tick.
func (w *World) tickBlock(p protocol.BlockPos, s uint16, name string) {
	switch {
	case isTorch(name):
		w.tickTorch(p, s)
	case name == "repeater":
		if w.locked(p, s) {
			return
		}
		on, should := is(s, "powered"), w.diodeInput(p, s) > 0
		switch {
		case on && !should:
			w.change(p, with(s, "powered", false), updateClients)
		case !on:
			// A pulse shorter than the delay is stretched to it.
			if w.change(p, with(s, "powered", true), updateClients) && !should {
				w.schedule(p, name, diodeDelay(s, name), priorityVeryHigh)
			}
		}
	case name == "comparator":
		w.refreshComparator(p, s)
	case name == "observer":
		if is(s, "powered") {
			w.change(p, with(s, "powered", false), updateClients)
		} else if w.change(p, with(s, "powered", true), updateClients) {
			w.schedule(p, name, 2, priorityNormal)
		}
		w.updateFront(p, s, name)
	case name == "redstone_lamp":
		if is(s, "lit") && !w.powered(p) {
			w.change(p, with(s, "lit", false), updateClients)
		}
	case isButton(name):
		if is(s, "powered") {
			w.checkButton(p, s, name)
		}
	case isPlate(name):
		if signal := w.ownSignal(p, s, name); signal > 0 {
			w.checkPlate(p, s, name, signal)
		}
	case name == "detector_rail":
		if is(s, "powered") {
			w.checkDetectorRail(p, s)
		}
	case name == "tripwire":
		if is(s, "powered") {
			w.checkTripwire(p, s)
		}
	case name == "tripwire_hook":
		w.calculateHook(p, s, false, true, -1, 0)
	case name == "dispenser" || name == "dropper" || name == "crafter":
		ev := &DispenseEvent{World: w, Pos: p, Block: name}
		if name == "crafter" {
			front, _, _ := strings.Cut(mcdata.Property(s, "orientation"), "_")
			ev.Facing = directionNamed(front).face
		} else {
			ev.Facing = faceOf(s).face
		}
		ask(&w.s.Hooks.Dispense, ev)
	case name == "target":
		if prop(s, "power") != 0 {
			w.change(p, withInt(s, "power", 0), updateAll)
		}
	case name == "lectern":
		w.powerLectern(p, s, false)
	case strings.HasSuffix(name, "lightning_rod"):
		w.change(p, with(s, "powered", false), updateAll)
		w.updateNeighborsAt(faceOf(s).opposite().from(p), name)
	case strings.HasSuffix(name, "sculk_sensor"):
		w.tickSculk(p, s, name)
	case name == "redstone_ore" || name == "deepslate_redstone_ore":
		if is(s, "lit") {
			w.change(p, with(s, "lit", false), updateAll)
		}
	case name == "big_dripleaf":
		w.tickDripleaf(p, s)
	}
}

func (w *World) checkBulb(p protocol.BlockPos, s uint16) {
	on := w.powered(p)
	if on == is(s, "powered") {
		return
	}
	n := s
	if on {
		n = with(s, "lit", !is(s, "lit"))
		sound := "block.copper_bulb.turn_off"
		if is(n, "lit") {
			sound = "block.copper_bulb.turn_on"
		}
		w.Sound(sound, p.Center(), 1, 1)
	}
	w.change(p, with(n, "powered", on), updateAll)
}

func fittingBase(head, base uint16) bool {
	name := "piston"
	if mcdata.Property(head, "type") == "sticky" {
		name = "sticky_piston"
	}
	return mcdata.BlockName(base) == name && is(base, "extended") && faceOf(base) == faceOf(head)
}

func (w *World) headSurvives(p protocol.BlockPos, s uint16) bool {
	base := w.Block(faceOf(s).opposite().from(p))
	return fittingBase(s, base) || mcdata.BlockName(base) == "moving_piston" && faceOf(base) == faceOf(s)
}

// supported reports a block that still has what it hangs on towards d.
func (w *World) supported(p protocol.BlockPos, s uint16, name string, d direction) bool {
	switch {
	case (name == "lever" || isButton(name)) && d == connected(s).opposite():
		return w.sturdy(d.from(p), connected(s))
	case name == "redstone_torch" && d == down:
		return w.holdsCenter(down.from(p), up)
	case (name == "redstone_wall_torch" || name == "tripwire_hook") && d == faceOf(s).opposite():
		return w.sturdy(d.from(p), faceOf(s))
	case isDiode(name) && d == down:
		return w.holdsRigid(down.from(p))
	case isPlate(name) && d == down:
		return w.holdsRigid(down.from(p)) || w.holdsCenter(down.from(p), up)
	case isDoor(name) && d == down && mcdata.Property(s, "half") == "lower":
		return w.sturdy(down.from(p), up)
	}
	return true
}

// updateShape is the state the block at p takes on seeing its neighbour on
// side d: 0 breaks it.
func (w *World) updateShape(p protocol.BlockPos, s uint16, d direction, neighbour protocol.BlockPos, state uint16) uint16 {
	name := mcdata.BlockName(s)
	if !w.supported(p, s, name, d) {
		return 0
	}
	switch {
	case name == "redstone_wire":
		return w.wireShape(p, s, d)
	case name == "repeater":
		if !d.sameAxis(faceOf(s)) {
			return with(s, "locked", w.locked(p, s))
		}
	case name == "observer":
		if faceOf(s) == d && !is(s, "powered") && !w.hasTick(p, name) {
			w.schedule(p, name, 2, priorityNormal)
		}
	case name == "piston_head":
		if d == faceOf(s).opposite() && !w.headSurvives(p, s) {
			return 0
		}
	case isDoor(name):
		lower := mcdata.Property(s, "half") == "lower"
		if d.vertical() && lower == (d == up) {
			if mcdata.BlockName(state) == name && mcdata.Property(state, "half") != mcdata.Property(s, "half") {
				return mcdata.With(state, "half", mcdata.Property(s, "half"))
			}
			return 0
		}
	case strings.HasSuffix(name, "_fence_gate"):
		if faceOf(s).clockwise().sameAxis(d) {
			wall := strings.HasSuffix(mcdata.BlockName(state), "_wall") ||
				strings.HasSuffix(mcdata.BlockName(w.Block(d.opposite().from(p))), "_wall")
			return with(s, "in_wall", wall)
		}
	case name == "note_block":
		if d.vertical() {
			return w.withInstrument(p, s)
		}
	}
	return s
}

// updateIndirectShapes reaches the blocks a state depends on beyond the six
// sides.
func (w *World) updateIndirectShapes(p protocol.BlockPos, s uint16, flags int) {
	if mcdata.BlockName(s) == "redstone_wire" {
		w.updateDiagonalWires(p, s, flags)
	}
}

// shapeFromNeighbours fits a state about to be set at p to what is around it.
func (w *World) shapeFromNeighbours(p protocol.BlockPos, s uint16) uint16 {
	switch mcdata.BlockName(s) {
	case "redstone_wire":
		return w.wireState(p, s)
	case "repeater":
		return with(s, "locked", w.locked(p, s))
	case "note_block":
		return w.withInstrument(p, s)
	}
	return s
}

// strikeRod powers a lightning rod struck by lightning.
func (w *World) strikeRod(p protocol.BlockPos) {
	s := w.Block(p)
	name := mcdata.BlockName(s)
	if !strings.HasSuffix(name, "lightning_rod") {
		return
	}
	w.change(p, with(s, "powered", true), updateAll)
	w.updateNeighborsAt(faceOf(s).opposite().from(p), name)
	w.schedule(p, name, 8, priorityNormal)
}
