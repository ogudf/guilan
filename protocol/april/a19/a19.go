// Package a19 implements the codec for 3D Shareware v1.34, the April Fools
// snapshot of 2019, on top of protocol/v498 as 1.14 (protocol 477): it has its
// blocks and packet formats. It was taken between 19w13b and 19w14a, before
// Update View Position, and numbers the packets in its own order. Nothing the
// snapshot added is sent. Import for side effects.
package a19

import (
	"strings"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v498"
)

const (
	// number is what the client sends in the handshake.
	number = 1
	base   = 477
)

// Play packets in the order the server jar registers them.
const clientbound = `spawn_entity spawn_entity_experience_orb spawn_entity_weather spawn_entity_living
spawn_entity_painting named_entity_spawn animation statistics block_break_animation tile_entity_data
block_action block_change boss_bar difficulty chat multi_block_change tab_complete declare_commands
transaction close_window open_horse_window window_items craft_progress_bar set_slot set_cooldown
custom_payload named_sound_effect kick_disconnect entity_status nbt_query_response explosion unload_chunk
game_state_change keep_alive map_chunk world_event world_particles login map entity rel_entity_move
entity_move_look entity_look vehicle_move open_book open_sign_entity craft_recipe_response abilities
combat_event player_info face_player position unlock_recipes entity_destroy remove_entity_effect
resource_pack_send respawn entity_head_rotation select_advancement_tab world_border camera held_item_slot
scoreboard_display_objective entity_metadata attach_entity entity_velocity entity_equipment experience
update_health scoreboard_objective set_passengers teams scoreboard_score spawn_position update_time title
stop_sound sound_effect entity_sound_effect playerlist_header collect entity_teleport advancements
entity_update_attributes entity_effect declare_recipes tags update_light open_window trade_list
update_view_distance`

const serverbound = `teleport_confirm query_block_nbt set_difficulty chat client_command settings tab_complete
transaction enchant_item window_click close_window custom_payload edit_book query_entity_nbt use_entity
lock_difficulty keep_alive flying position position_look look vehicle_move steer_boat pick_item
craft_recipe_request abilities block_dig entity_action steer_vehicle crafting_book_data name_item
resource_pack_receive advancement_tab select_trade set_beacon_effect held_item_slot update_command_block
update_command_block_minecart set_creative_slot update_jigsaw_block update_structure_block update_sign
arm_animation spectate block_place use_item`

func numbers(names string) map[string]int32 {
	m := map[string]int32{}
	for i, name := range strings.Fields(names) {
		m[name] = int32(i)
	}
	return m
}

// New returns the dialect of 3D Shareware v1.34.
func New() *v110.Dialect {
	d := v498.New()
	v110.Drop[p.UpdateViewPosition](d, p.StatePlay)
	d.After = follow(d.After)
	return d
}

func init() {
	New().Register(v110.Release{Protocol: base, Name: "3D Shareware v1.34", Snapshot: number,
		IDs: map[p.State]v110.PacketIDs{
			p.StateLogin: v110.LoginIDs,
			p.StatePlay:  {Clientbound: numbers(clientbound), Serverbound: numbers(serverbound)},
		}})
}
