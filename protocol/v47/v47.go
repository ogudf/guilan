// Package v47 implements the codec for Java Edition 1.8 - 1.8.9 (protocol 47).
// It is a link of the chain below the root: it takes the dialect of 1.9 and
// undoes what 1.9 changed. Fixed point coordinates, one hand, no teleport
// confirm, no boss bar and no cooldown, and chunks and metadata of their own.
// Import for side effects.
package v47

import (
	"strings"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// New returns the dialect of 1.8.
func New() *v110.Dialect {
	d := v110.New()
	d.LastEffect = 23 // saturation
	d.SoundName = soundName
	encoding(d)
	decoding(d)
	return d
}

// Packet numbers are the position in these lists.
const (
	clientbound = "keep_alive login chat update_time entity_equipment spawn_position update_health respawn " +
		"position held_item_slot bed animation named_entity_spawn collect spawn_entity spawn_entity_living " +
		"spawn_entity_painting spawn_entity_experience_orb entity_velocity entity_destroy entity rel_entity_move " +
		"entity_look entity_move_look entity_teleport entity_head_rotation entity_status attach_entity " +
		"entity_metadata entity_effect remove_entity_effect experience entity_update_attributes map_chunk " +
		"multi_block_change block_change block_action block_break_animation map_chunk_bulk explosion world_event " +
		"named_sound_effect world_particles game_state_change spawn_entity_weather open_window close_window " +
		"set_slot window_items craft_progress_bar transaction update_sign map tile_entity_data open_sign_entity " +
		"statistics player_info abilities tab_complete scoreboard_objective scoreboard_score " +
		"scoreboard_display_objective teams custom_payload kick_disconnect difficulty combat_event camera " +
		"world_border title set_compression playerlist_header resource_pack_send update_entity_nbt"
	serverbound = "keep_alive chat use_entity flying position look position_look block_dig block_place " +
		"held_item_slot arm_animation entity_action steer_vehicle close_window window_click transaction " +
		"set_creative_slot enchant_item update_sign abilities tab_complete settings client_command " +
		"custom_payload spectate resource_pack_receive"
)

func numbers(names string) map[string]int32 {
	m := map[string]int32{}
	for i, n := range strings.Fields(names) {
		m[n] = int32(i)
	}
	return m
}

// IDs are the packet numbers of 1.8.
func IDs() map[p.State]v110.PacketIDs {
	return map[p.State]v110.PacketIDs{
		p.StateLogin: v110.LoginIDs,
		p.StatePlay:  {Clientbound: numbers(clientbound), Serverbound: numbers(serverbound)},
	}
}

func init() {
	introduce()
	New().Register(v110.Release{Protocol: 47, Name: "1.8", IDs: IDs(), ByteDimension: true, NoChunkEntities: true})
}
