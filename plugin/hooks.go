package plugin

import (
	"reflect"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// call hands an event to one listener and returns whether the chain goes on.
type call func(ev any) bool

// joiner puts one listener of a server event in the chain of its hook.
type joiner func(c *Context, fn func(any) bool, at Priority) (remove func())

// join makes the listeners of E members of hook, among the game's own and in
// the same order. adapt builds the function of the hook around one of them.
func joinAs[E, F any](m *Manager, hook *server.Hook[F], adapt func(call) F) {
	m.joins[reflect.TypeFor[E]()] = func(c *Context, fn func(any) bool, at Priority) func() {
		return hook.Add(adapt(func(ev any) bool {
			next := true // a listener that panics does not stop the chain
			if c.running() {
				c.guard(func() { next = fn(ev) })
			}
			return next
		}), at)
	}
}

// hook says which hook each event of the server is. Those of a hook that is
// still a slice are fired from it.
func (m *Manager) hook() {
	h := &m.env.Server.Hooks
	m.joins = map[reflect.Type]joiner{}
	joinAs[*server.JoinEvent](m, &h.PreJoin, func(l call) func(*server.JoinEvent) bool {
		return func(ev *server.JoinEvent) bool { return l(ev) }
	})
	joinAs[*PlayerJoinEvent](m, &h.Join, func(l call) func(p *server.Player) bool {
		return func(p *server.Player) bool {
			e := &PlayerJoinEvent{Player: p}
			return l(e)
		}
	})
	joinAs[*PlayerQuitEvent](m, &h.Quit, func(l call) func(p *server.Player) bool {
		return func(p *server.Player) bool {
			e := &PlayerQuitEvent{Player: p}
			return l(e)
		}
	})
	joinAs[*InboundEvent](m, &h.Inbound, func(l call) func(p *server.Player, packet protocol.Packet) bool {
		return func(p *server.Player, packet protocol.Packet) bool {
			e := &InboundEvent{Player: p, Packet: packet}
			return l(e) && !e.Cancelled
		}
	})
	joinAs[*EnterWorldEvent](m, &h.EnterWorld, func(l call) func(p *server.Player, world *server.World) bool {
		return func(p *server.Player, world *server.World) bool {
			e := &EnterWorldEvent{Player: p, World: world}
			return l(e)
		}
	})
	joinAs[*LeaveWorldEvent](m, &h.LeaveWorld, func(l call) func(p *server.Player, world *server.World) bool {
		return func(p *server.Player, world *server.World) bool {
			e := &LeaveWorldEvent{Player: p, World: world}
			return l(e)
		}
	})
	joinAs[*PacketEvent](m, &h.Packet, func(l call) func(p *server.Player, packet protocol.Packet) bool {
		return func(p *server.Player, packet protocol.Packet) bool {
			e := &PacketEvent{Player: p, Packet: packet}
			return l(e) && !e.Cancelled
		}
	})
	joinAs[*ActivityEvent](m, &h.Activity, func(l call) func(p *server.Player) bool {
		return func(p *server.Player) bool {
			e := &ActivityEvent{Player: p}
			return l(e)
		}
	})
	joinAs[*ListedEvent](m, &h.Listed, func(l call) func(viewer, other *server.Player) bool {
		return func(viewer, other *server.Player) bool {
			e := &ListedEvent{Viewer: viewer, Other: other}
			return l(e) && !e.Cancelled
		}
	})
	joinAs[*server.MoveEvent](m, &h.Move, func(l call) func(*server.MoveEvent) bool {
		return func(ev *server.MoveEvent) bool { return l(ev) }
	})
	joinAs[*TeleportEvent](m, &h.Teleport, func(l call) func(p *server.Player, to protocol.Location) bool {
		return func(p *server.Player, to protocol.Location) bool {
			e := &TeleportEvent{Player: p, To: to}
			return l(e)
		}
	})
	joinAs[*VelocityEvent](m, &h.Velocity, func(l call) func(p *server.Player, velocity protocol.Vec3) bool {
		return func(p *server.Player, velocity protocol.Vec3) bool {
			e := &VelocityEvent{Player: p, Velocity: velocity}
			return l(e)
		}
	})
	joinAs[*AttackEvent](m, &h.Attack, func(l call) func(ev *server.InteractEvent) bool {
		return func(ev *server.InteractEvent) bool {
			e := &AttackEvent{ev}
			return l(e)
		}
	})
	joinAs[*InteractEvent](m, &h.Interact, func(l call) func(ev *server.InteractEvent) bool {
		return func(ev *server.InteractEvent) bool {
			e := &InteractEvent{ev}
			return l(e)
		}
	})
	joinAs[*SwingEvent](m, &h.Swing, func(l call) func(p *server.Player, hand protocol.Hand) bool {
		return func(p *server.Player, hand protocol.Hand) bool {
			e := &SwingEvent{Player: p, Hand: hand}
			return l(e)
		}
	})
	joinAs[*StabEvent](m, &h.Stab, func(l call) func(p *server.Player) bool {
		return func(p *server.Player) bool {
			e := &StabEvent{Player: p}
			return l(e)
		}
	})
	joinAs[*server.DigEvent](m, &h.Dig, func(l call) func(*server.DigEvent) bool {
		return func(ev *server.DigEvent) bool { return l(ev) }
	})
	joinAs[*BrokenEvent](m, &h.Broken, func(l call) func(p *server.Player, pos protocol.BlockPos, state uint16) bool {
		return func(p *server.Player, pos protocol.BlockPos, state uint16) bool {
			e := &BrokenEvent{Player: p, Pos: pos, State: state}
			return l(e)
		}
	})
	joinAs[*server.PlaceEvent](m, &h.Place, func(l call) func(*server.PlaceEvent) bool {
		return func(ev *server.PlaceEvent) bool { return l(ev) }
	})
	joinAs[*server.UseEvent](m, &h.Use, func(l call) func(*server.UseEvent) bool {
		return func(ev *server.UseEvent) bool { return l(ev) }
	})
	joinAs[*ReleaseUseEvent](m, &h.ReleaseUse, func(l call) func(p *server.Player) bool {
		return func(p *server.Player) bool {
			e := &ReleaseUseEvent{Player: p}
			return l(e)
		}
	})
	joinAs[*HeldSlotEvent](m, &h.HeldSlot, func(l call) func(p *server.Player, slot int) bool {
		return func(p *server.Player, slot int) bool {
			e := &HeldSlotEvent{Player: p, Slot: slot}
			return l(e)
		}
	})
	joinAs[*ActionEvent](m, &h.Action, func(l call) func(p *server.Player, action protocol.ActionKind) bool {
		return func(p *server.Player, action protocol.ActionKind) bool {
			e := &ActionEvent{Player: p, Action: action}
			return l(e)
		}
	})
	joinAs[*server.ItemEvent](m, &h.Item, func(l call) func(*server.ItemEvent) bool {
		return func(ev *server.ItemEvent) bool { return l(ev) }
	})
	joinAs[*CriterionEvent](m, &h.Criterion, func(l call) func(p *server.Player, row server.AdvancementProgress) bool {
		return func(p *server.Player, row server.AdvancementProgress) bool {
			e := &CriterionEvent{Player: p, Progress: row}
			return l(e)
		}
	})
	joinAs[*AdvancementEvent](m, &h.Advancement, func(l call) func(p *server.Player, id string) bool {
		return func(p *server.Player, id string) bool {
			e := &AdvancementEvent{Player: p, ID: id}
			return l(e)
		}
	})
	joinAs[*server.ChatEvent](m, &h.Chat, func(l call) func(*server.ChatEvent) bool {
		return func(ev *server.ChatEvent) bool { return l(ev) }
	})
	joinAs[*server.CommandEvent](m, &h.Command, func(l call) func(*server.CommandEvent) bool {
		return func(ev *server.CommandEvent) bool { return l(ev) }
	})
	joinAs[*ClickEvent](m, &h.Click, func(l call) func(p *server.Player, click *protocol.ClickWindow) bool {
		return func(p *server.Player, click *protocol.ClickWindow) bool {
			e := &ClickEvent{Player: p, Click: click}
			return l(e) && !e.Handled
		}
	})
	joinAs[*ClosedEvent](m, &h.Closed, func(l call) func(p *server.Player, window byte) bool {
		return func(p *server.Player, window byte) bool {
			e := &ClosedEvent{Player: p, Window: window}
			return l(e)
		}
	})
	joinAs[*ClientCommandEvent](m, &h.ClientCommand, func(l call) func(p *server.Player, command int32) bool {
		return func(p *server.Player, command int32) bool {
			e := &ClientCommandEvent{Player: p, Command: command}
			return l(e)
		}
	})
	joinAs[*SkinChangedEvent](m, &h.SkinChanged, func(l call) func(p *server.Player) bool {
		return func(p *server.Player) bool {
			e := &SkinChangedEvent{Player: p}
			return l(e)
		}
	})
	joinAs[*TickEvent](m, &h.Tick, func(l call) func(world *server.World) bool {
		return func(world *server.World) bool {
			e := &TickEvent{World: world}
			return l(e)
		}
	})
	joinAs[*WorldRemovedEvent](m, &h.WorldRemoved, func(l call) func(world *server.World) bool {
		return func(world *server.World) bool {
			e := &WorldRemovedEvent{World: world}
			return l(e)
		}
	})
	joinAs[*CanSeeEvent](m, &h.CanSee, func(l call) func(viewer *server.Player, target *server.Entity) bool {
		return func(viewer *server.Player, target *server.Entity) bool {
			e := &CanSeeEvent{Viewer: viewer, Target: target}
			return l(e) && !e.Cancelled
		}
	})
	joinAs[*WorldPanicEvent](m, &h.WorldPanic, func(l call) func(world *server.World, value any) bool {
		return func(world *server.World, value any) bool {
			e := &WorldPanicEvent{World: world, Value: value}
			return l(e)
		}
	})
	joinAs[*server.EffectEvent](m, &h.Effect, func(l call) func(*server.EffectEvent) bool {
		return func(ev *server.EffectEvent) bool { return l(ev) }
	})
	joinAs[*server.EffectActionEvent](m, &h.EffectAction, func(l call) func(*server.EffectActionEvent) bool {
		return func(ev *server.EffectActionEvent) bool { return l(ev) }
	})
	joinAs[*server.EatEvent](m, &h.Eat, func(l call) func(*server.EatEvent) bool {
		return func(ev *server.EatEvent) bool { return l(ev) }
	})
	joinAs[*server.FoodChangeEvent](m, &h.FoodChange, func(l call) func(*server.FoodChangeEvent) bool {
		return func(ev *server.FoodChangeEvent) bool { return l(ev) }
	})
	joinAs[*server.ExhaustEvent](m, &h.Exhaust, func(l call) func(*server.ExhaustEvent) bool {
		return func(ev *server.ExhaustEvent) bool { return l(ev) }
	})
	joinAs[*server.RegenEvent](m, &h.Regen, func(l call) func(*server.RegenEvent) bool {
		return func(ev *server.RegenEvent) bool { return l(ev) }
	})
	joinAs[*server.StarveEvent](m, &h.Starve, func(l call) func(*server.StarveEvent) bool {
		return func(ev *server.StarveEvent) bool { return l(ev) }
	})
	joinAs[*server.BlockContactEvent](m, &h.BlockContact, func(l call) func(*server.BlockContactEvent) bool {
		return func(ev *server.BlockContactEvent) bool { return l(ev) }
	})
	joinAs[*server.MerchantEvent](m, &h.MerchantOpen, func(l call) func(*server.MerchantEvent) bool {
		return func(ev *server.MerchantEvent) bool { return l(ev) }
	})
	joinAs[*MerchantCloseEvent](m, &h.MerchantClose, func(l call) func(p *server.Player, mc *server.Merchant) bool {
		return func(p *server.Player, mc *server.Merchant) bool {
			return l(&MerchantCloseEvent{Player: p, Merchant: mc})
		}
	})
	joinAs[*TradeSelectEvent](m, &h.TradeSelect, func(l call) func(p *server.Player, mc *server.Merchant, index int) bool {
		return func(p *server.Player, mc *server.Merchant, index int) bool {
			return l(&TradeSelectEvent{Player: p, Merchant: mc, Index: index})
		}
	})
	joinAs[*server.TradeEvent](m, &h.Trade, func(l call) func(*server.TradeEvent) bool {
		return func(ev *server.TradeEvent) bool { return l(ev) }
	})
	joinAs[*TradedEvent](m, &h.Traded, func(l call) func(*server.TradeEvent) bool {
		return func(ev *server.TradeEvent) bool { return l(&TradedEvent{ev}) }
	})
	joinAs[*server.RedstoneEvent](m, &h.Redstone, func(l call) func(*server.RedstoneEvent) bool {
		return func(ev *server.RedstoneEvent) bool { return l(ev) }
	})
	joinAs[*server.DispenseEvent](m, &h.Dispense, func(l call) func(*server.DispenseEvent) bool {
		return func(ev *server.DispenseEvent) bool { return l(ev) }
	})
	joinAs[*server.TNTEvent](m, &h.TNT, func(l call) func(*server.TNTEvent) bool {
		return func(ev *server.TNTEvent) bool { return l(ev) }
	})
	joinAs[*BlockDropEvent](m, &h.BlockDrop, func(l call) func(*server.World, protocol.BlockPos, uint16) bool {
		return func(w *server.World, pos protocol.BlockPos, state uint16) bool {
			return l(&BlockDropEvent{World: w, Pos: pos, State: state})
		}
	})
	joinAs[*server.PistonEvent](m, &h.Piston, func(l call) func(*server.PistonEvent) bool {
		return func(ev *server.PistonEvent) bool { return l(ev) }
	})
	joinAs[*server.NoteEvent](m, &h.NoteBlock, func(l call) func(*server.NoteEvent) bool {
		return func(ev *server.NoteEvent) bool { return l(ev) }
	})
	joinAs[*server.RedstoneUseEvent](m, &h.RedstoneUse, func(l call) func(*server.RedstoneUseEvent) bool {
		return func(ev *server.RedstoneUseEvent) bool { return l(ev) }
	})
	joinAs[*server.ComparatorEvent](m, &h.ComparatorSignal, func(l call) func(*server.ComparatorEvent) bool {
		return func(ev *server.ComparatorEvent) bool { return l(ev) }
	})
}
