package server

import (
	"slices"

	"github.com/ogudf/guilan/protocol"
)

// Trade is one offer of a Merchant. Buy and Sell are required, Buy2 is an
// optional second cost.
//
// A cost that is only an item and a count accepts any stack of that item
// without a custom ItemStack.Tag; one with a name, enchantments or anything
// else accepts only equal stacks.
type Trade struct {
	Buy, Buy2, Sell protocol.ItemStack
	Uses            int
	MaxUses         int // 0 for no limit
	XP              int // experience the villager gains
	Reward          int // experience the player gains
}

// SoldOut reports an offer used up to its limit.
func (t Trade) SoldOut() bool { return t.MaxUses > 0 && t.Uses >= t.MaxUses }

// Merchant is the trading inventory of a shop: a villager, a wandering trader or
// any other entity. Show it with
// containers.Manager.OpenMerchant or bind it to an entity with
// containers.Manager.BindMerchant.
//
// It belongs to one world goroutine. Call Changed after writing to the fields
// so that open windows follow. The fields can be saved and loaded as they are.
type Merchant struct {
	Title  protocol.Text
	Trades []Trade
	// Level (1 to 5) and XP draw the bar of 1.14+ when ShowProgress is on.
	Level, XP    int
	ShowProgress bool

	// Events of this shop, run after the ones of Hooks of the same name and
	// in the same way: false stops the chain and refuses. OnTrade only runs for
	// an exchange that is paid for and fits the player, so unless a function
	// refuses it, it happens.
	OnOpen  Hook[func(*MerchantEvent) bool]     `json:"-"`
	OnClose Hook[func(*Player, *Merchant) bool] `json:"-"`
	OnTrade Hook[func(*TradeEvent) bool]        `json:"-"`

	version uint32
}

// NewMerchant builds a level 1 merchant.
func NewMerchant(title protocol.Text, trades ...Trade) *Merchant {
	return &Merchant{Title: title, Trades: trades, Level: 1}
}

// Clone copies the title, offers and progress, not the events: put it in
// MerchantEvent.Merchant to show one player offers of their own.
func (m *Merchant) Clone() *Merchant {
	return &Merchant{Title: m.Title, Trades: slices.Clone(m.Trades), Level: m.Level, XP: m.XP,
		ShowProgress: m.ShowProgress}
}

// Add appends offers.
func (m *Merchant) Add(trades ...Trade) {
	m.Trades = append(m.Trades, trades...)
	m.Changed()
}

// Remove deletes the offer at i, if there is one.
func (m *Merchant) Remove(i int) {
	if i >= 0 && i < len(m.Trades) {
		m.Trades = append(m.Trades[:i:i], m.Trades[i+1:]...)
		m.Changed()
	}
}

// Restock zeroes the uses of every offer.
func (m *Merchant) Restock() {
	for i := range m.Trades {
		m.Trades[i].Uses = 0
	}
	m.Changed()
}

// Changed makes open windows send the offers again.
func (m *Merchant) Changed() { m.version++ }

// Version grows on every Changed.
func (m *Merchant) Version() uint32 { return m.version }

// MerchantEvent is a merchant window about to open; cancel to keep it shut.
//
// Writing to Merchant changes the shop for everyone. To change it for this
// opening only, replace it first: e.Merchant = e.Merchant.Clone().
type MerchantEvent struct {
	Cancel
	Player   *Player
	Merchant *Merchant // what will be shown
	Shop     *Merchant // what was opened, whose events run
	Entity   *Entity   // the shopkeeper; nil if the window has none
}

// TradeEvent is one successful exchange about to be applied; cancel to refuse
// it. Every field below Index may be changed. A shift click runs it once per
// exchange.
type TradeEvent struct {
	Cancel
	Player   *Player
	Merchant *Merchant // shown, whose offer is used
	Shop     *Merchant // opened (the same, unless replaced on open)
	Index    int       // of Merchant.Trades
	// Paid is what is taken for Buy and Buy2. Only the counts matter: 0 takes
	// nothing, and no more than what is in the window is taken.
	Paid   [2]protocol.ItemStack
	Result protocol.ItemStack // what the player gets; empty refuses
	XP     int                // villager experience
	Reward int                // player experience
}
