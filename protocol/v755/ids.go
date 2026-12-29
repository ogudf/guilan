package v755

// Play packet numbers by minecraft-data name, from testdata. 1.17.1 differs only
// in Destroy Entities.
var clientbound = []string{
	"spawn_entity", "spawn_entity_experience_orb", "spawn_entity_living", "spawn_entity_painting",
	"named_entity_spawn", "sculk_vibration_signal", "animation", "statistics",
	"acknowledge_player_digging", "block_break_animation", "tile_entity_data", "block_action",
	"block_change", "boss_bar", "difficulty", "chat", "clear_titles", "tab_complete", "declare_commands",
	"close_window", "window_items", "craft_progress_bar", "set_slot", "set_cooldown", "custom_payload",
	"named_sound_effect", "kick_disconnect", "entity_status", "explosion", "unload_chunk",
	"game_state_change", "open_horse_window", "initialize_world_border", "keep_alive", "map_chunk",
	"world_event", "world_particles", "update_light", "login", "map", "trade_list", "rel_entity_move",
	"entity_move_look", "entity_look", "vehicle_move", "open_book", "open_window", "open_sign_entity",
	"ping", "craft_recipe_response", "abilities", "end_combat_event", "enter_combat_event",
	"death_combat_event", "player_info", "face_player", "position", "unlock_recipes", "destroy_entity",
	"remove_entity_effect", "resource_pack_send", "respawn", "entity_head_rotation", "multi_block_change",
	"select_advancement_tab", "action_bar", "world_border_center", "world_border_lerp_size",
	"world_border_size", "world_border_warning_delay", "world_border_warning_reach", "camera",
	"held_item_slot", "update_view_position", "update_view_distance", "spawn_position",
	"scoreboard_display_objective", "entity_metadata", "attach_entity", "entity_velocity",
	"entity_equipment", "experience", "update_health", "scoreboard_objective", "set_passengers", "teams",
	"scoreboard_score", "set_title_subtitle", "update_time", "set_title_text", "set_title_time",
	"entity_sound_effect", "sound_effect", "stop_sound", "playerlist_header", "nbt_query_response",
	"collect", "entity_teleport", "advancements", "entity_update_attributes", "entity_effect",
	"declare_recipes", "tags",
}

var serverbound = []string{
	"teleport_confirm", "query_block_nbt", "set_difficulty", "chat", "client_command", "settings",
	"tab_complete", "enchant_item", "window_click", "close_window", "custom_payload", "edit_book",
	"query_entity_nbt", "use_entity", "generate_structure", "keep_alive", "lock_difficulty", "position",
	"position_look", "look", "flying", "vehicle_move", "steer_boat", "pick_item", "craft_recipe_request",
	"abilities", "block_dig", "entity_action", "steer_vehicle", "pong", "recipe_book", "displayed_recipe",
	"name_item", "resource_pack_receive", "advancement_tab", "select_trade", "set_beacon_effect",
	"held_item_slot", "update_command_block", "update_command_block_minecart", "set_creative_slot",
	"update_jigsaw_block", "update_structure_block", "update_sign", "arm_animation", "spectate",
	"block_place", "use_item",
}
