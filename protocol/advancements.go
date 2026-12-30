package protocol

// Advancements (clientbound, 1.12+) adds to or replaces the advancement screen
// of the client and tells what is done.
type Advancements struct {
	Reset    bool // forget what was sent before
	Added    []Advancement
	Progress []CriteriaProgress
}

// Advancement is one node of a tab. Every advancement needs its parent to be
// sent with it or before it.
type Advancement struct {
	ID, Parent   string
	Display      AdvancementDisplay
	Requirements [][]string // done when every group has one criterion done
}

// AdvancementDisplay is how an advancement is drawn.
type AdvancementDisplay struct {
	Title, Description Text
	Icon               ItemStack
	Frame              int32  // 0 task, 1 challenge, 2 goal
	Background         string // "minecraft:gui/...", only on the root of a tab
	Toast, Hidden      bool
	X, Y               float32
}

// CriteriaProgress is the state of the criteria of one advancement.
type CriteriaProgress struct {
	ID       string
	Criteria []CriterionDone
}

// CriterionDone is one criterion; At is in Unix milliseconds, 0 if not done.
type CriterionDone struct {
	Name string
	At   int64
}
