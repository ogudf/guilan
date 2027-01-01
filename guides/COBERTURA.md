# Cobertura do catálogo de itens

Gerado por `go test ./items -run Report -update`; não edite à mão. O que não está aqui é recusado por `Sanitize`.

**Atenção:** a marca diz o que `guilan/items` modela (tabelas e funções). Não diz que um jogo já usa: a ligação é feita por cada jogo, e os testes cobrem só parte das funções. Nada foi conferido com um cliente Minecraft real; os números vêm de conhecimento do vanilla, não de extração do jogo.

- completo: o comportamento vanilla que importa em jogo está modelado.
- parcial: falta o que diz a última coluna.

Total: 239 itens, 219 completos, 20 parciais.

## bloco

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| white_wool | completo | bloco | 47 |  |
| white_terracotta | completo | bloco | 47 |  |
| white_stained_glass | completo | bloco | 47 |  |
| white_bed | completo | bloco | 335 |  |
| orange_wool | completo | bloco | 47 |  |
| orange_terracotta | completo | bloco | 47 |  |
| orange_stained_glass | completo | bloco | 47 |  |
| orange_bed | completo | bloco | 335 |  |
| magenta_wool | completo | bloco | 47 |  |
| magenta_terracotta | completo | bloco | 47 |  |
| magenta_stained_glass | completo | bloco | 47 |  |
| magenta_bed | completo | bloco | 335 |  |
| light_blue_wool | completo | bloco | 47 |  |
| light_blue_terracotta | completo | bloco | 47 |  |
| light_blue_stained_glass | completo | bloco | 47 |  |
| light_blue_bed | completo | bloco | 335 |  |
| yellow_wool | completo | bloco | 47 |  |
| yellow_terracotta | completo | bloco | 47 |  |
| yellow_stained_glass | completo | bloco | 47 |  |
| yellow_bed | completo | bloco | 335 |  |
| lime_wool | completo | bloco | 47 |  |
| lime_terracotta | completo | bloco | 47 |  |
| lime_stained_glass | completo | bloco | 47 |  |
| lime_bed | completo | bloco | 335 |  |
| pink_wool | completo | bloco | 47 |  |
| pink_terracotta | completo | bloco | 47 |  |
| pink_stained_glass | completo | bloco | 47 |  |
| pink_bed | completo | bloco | 335 |  |
| gray_wool | completo | bloco | 47 |  |
| gray_terracotta | completo | bloco | 47 |  |
| gray_stained_glass | completo | bloco | 47 |  |
| gray_bed | completo | bloco | 335 |  |
| light_gray_wool | completo | bloco | 47 |  |
| light_gray_terracotta | completo | bloco | 47 |  |
| light_gray_stained_glass | completo | bloco | 47 |  |
| light_gray_bed | completo | bloco | 335 |  |
| cyan_wool | completo | bloco | 47 |  |
| cyan_terracotta | completo | bloco | 47 |  |
| cyan_stained_glass | completo | bloco | 47 |  |
| cyan_bed | completo | bloco | 335 |  |
| purple_wool | completo | bloco | 47 |  |
| purple_terracotta | completo | bloco | 47 |  |
| purple_stained_glass | completo | bloco | 47 |  |
| purple_bed | completo | bloco | 335 |  |
| blue_wool | completo | bloco | 47 |  |
| blue_terracotta | completo | bloco | 47 |  |
| blue_stained_glass | completo | bloco | 47 |  |
| blue_bed | completo | bloco | 335 |  |
| brown_wool | completo | bloco | 47 |  |
| brown_terracotta | completo | bloco | 47 |  |
| brown_stained_glass | completo | bloco | 47 |  |
| brown_bed | completo | bloco | 335 |  |
| green_wool | completo | bloco | 47 |  |
| green_terracotta | completo | bloco | 47 |  |
| green_stained_glass | completo | bloco | 47 |  |
| green_bed | completo | bloco | 335 |  |
| red_wool | completo | bloco | 47 |  |
| red_terracotta | completo | bloco | 47 |  |
| red_stained_glass | completo | bloco | 47 |  |
| red_bed | completo | bloco | 47 |  |
| black_wool | completo | bloco | 47 |  |
| black_terracotta | completo | bloco | 47 |  |
| black_stained_glass | completo | bloco | 47 |  |
| black_bed | completo | bloco | 335 |  |
| oak_planks | completo | bloco | 47 |  |
| spruce_planks | completo | bloco | 47 |  |
| birch_planks | completo | bloco | 47 |  |
| jungle_planks | completo | bloco | 47 |  |
| acacia_planks | completo | bloco | 47 |  |
| dark_oak_planks | completo | bloco | 47 |  |
| crimson_planks | completo | bloco | 735 |  |
| warped_planks | completo | bloco | 735 |  |
| obsidian | completo | bloco, defesa | 47 |  |
| cobblestone | completo | bloco | 47 |  |
| sandstone | completo | bloco | 47 |  |
| red_sandstone | completo | bloco | 47 |  |
| end_stone | completo | bloco | 47 |  |
| terracotta | completo | bloco | 47 |  |
| glass | completo | bloco | 47 |  |
| ladder | completo | bloco, mobilidade | 47 |  |
| cobweb | completo | bloco, controle, defesa | 47 |  |
| ice | completo | bloco | 47 |  |
| packed_ice | completo | bloco | 47 |  |
| blue_ice | completo | bloco | 393 |  |
| slime_block | completo | bloco, mobilidade | 47 |  |
| tnt | completo | bloco, controle | 47 |  |
| respawn_anchor | completo | bloco, controle | 735 |  |
| glowstone | completo | bloco | 47 |  |

## arma

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| wooden_sword | completo | corpo a corpo | 47 |  |
| wooden_spear | parcial | corpo a corpo | 774 | valores provisórios |
| golden_sword | completo | corpo a corpo | 47 |  |
| golden_spear | parcial | corpo a corpo | 774 | valores provisórios |
| stone_sword | completo | corpo a corpo | 47 |  |
| stone_spear | parcial | corpo a corpo | 774 | valores provisórios |
| copper_sword | completo | corpo a corpo | 773 |  |
| copper_spear | parcial | corpo a corpo | 774 | valores provisórios |
| iron_sword | completo | corpo a corpo | 47 |  |
| iron_spear | parcial | corpo a corpo | 774 | valores provisórios |
| diamond_sword | completo | corpo a corpo | 47 |  |
| diamond_spear | parcial | corpo a corpo | 774 | valores provisórios |
| netherite_sword | completo | corpo a corpo | 735 |  |
| netherite_spear | parcial | corpo a corpo | 774 | valores provisórios |
| bow | completo | distância | 47 |  |
| crossbow | completo | distância | 477 |  |
| trident | completo | corpo a corpo, distância | 393 |  |
| mace | completo | corpo a corpo | 767 |  |

## ferramenta

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| wooden_axe | completo | corpo a corpo | 47 |  |
| wooden_pickaxe | completo | corpo a corpo | 47 |  |
| wooden_shovel | completo | corpo a corpo | 47 |  |
| wooden_hoe | completo |  | 47 |  |
| golden_axe | completo | corpo a corpo | 47 |  |
| golden_pickaxe | completo | corpo a corpo | 47 |  |
| golden_shovel | completo | corpo a corpo | 47 |  |
| golden_hoe | completo |  | 47 |  |
| stone_axe | completo | corpo a corpo | 47 |  |
| stone_pickaxe | completo | corpo a corpo | 47 |  |
| stone_shovel | completo | corpo a corpo | 47 |  |
| stone_hoe | completo |  | 47 |  |
| copper_axe | completo | corpo a corpo | 773 |  |
| copper_pickaxe | completo | corpo a corpo | 773 |  |
| copper_shovel | completo | corpo a corpo | 773 |  |
| copper_hoe | completo |  | 773 |  |
| iron_axe | completo | corpo a corpo | 47 |  |
| iron_pickaxe | completo | corpo a corpo | 47 |  |
| iron_shovel | completo | corpo a corpo | 47 |  |
| iron_hoe | completo |  | 47 |  |
| diamond_axe | completo | corpo a corpo | 47 |  |
| diamond_pickaxe | completo | corpo a corpo | 47 |  |
| diamond_shovel | completo | corpo a corpo | 47 |  |
| diamond_hoe | completo |  | 47 |  |
| netherite_axe | completo | corpo a corpo | 735 |  |
| netherite_pickaxe | completo | corpo a corpo | 735 |  |
| netherite_shovel | completo | corpo a corpo | 735 |  |
| netherite_hoe | completo |  | 735 |  |
| shears | completo |  | 47 |  |
| fishing_rod | parcial | controle | 47 | puxa entidades; sem saque de pesca |
| flint_and_steel | completo | controle | 47 |  |

## armadura

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| leather_helmet | completo | defesa | 47 |  |
| leather_chestplate | completo | defesa | 47 |  |
| leather_leggings | completo | defesa | 47 |  |
| leather_boots | completo | defesa | 47 |  |
| golden_helmet | completo | defesa | 47 |  |
| golden_chestplate | completo | defesa | 47 |  |
| golden_leggings | completo | defesa | 47 |  |
| golden_boots | completo | defesa | 47 |  |
| chainmail_helmet | completo | defesa | 47 |  |
| chainmail_chestplate | completo | defesa | 47 |  |
| chainmail_leggings | completo | defesa | 47 |  |
| chainmail_boots | completo | defesa | 47 |  |
| copper_helmet | completo | defesa | 773 |  |
| copper_chestplate | completo | defesa | 773 |  |
| copper_leggings | completo | defesa | 773 |  |
| copper_boots | completo | defesa | 773 |  |
| iron_helmet | completo | defesa | 47 |  |
| iron_chestplate | completo | defesa | 47 |  |
| iron_leggings | completo | defesa | 47 |  |
| iron_boots | completo | defesa | 47 |  |
| diamond_helmet | completo | defesa | 47 |  |
| diamond_chestplate | completo | defesa | 47 |  |
| diamond_leggings | completo | defesa | 47 |  |
| diamond_boots | completo | defesa | 47 |  |
| netherite_helmet | completo | defesa | 735 |  |
| netherite_chestplate | completo | defesa | 735 |  |
| netherite_leggings | completo | defesa | 735 |  |
| netherite_boots | completo | defesa | 735 |  |
| turtle_helmet | completo | defesa | 393 |  |
| elytra | completo | mobilidade, defesa | 107 |  |
| wolf_armor | completo | defesa | 766 |  |

## comida

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| apple | completo | cura | 47 |  |
| baked_potato | completo | cura | 47 |  |
| beef | completo | cura | 47 |  |
| beetroot | completo | cura | 107 |  |
| beetroot_soup | completo | cura | 107 |  |
| bread | completo | cura | 47 |  |
| carrot | completo | cura | 47 |  |
| chicken | completo | cura | 47 |  |
| chorus_fruit | completo | cura, mobilidade | 107 |  |
| cod | completo | cura | 47 |  |
| cooked_beef | completo | cura | 47 |  |
| cooked_chicken | completo | cura | 47 |  |
| cooked_cod | completo | cura | 47 |  |
| cooked_mutton | completo | cura | 47 |  |
| cooked_porkchop | completo | cura | 47 |  |
| cooked_rabbit | completo | cura | 47 |  |
| cooked_salmon | completo | cura | 47 |  |
| cookie | completo | cura | 47 |  |
| dried_kelp | completo | cura | 393 |  |
| enchanted_golden_apple | completo | cura | 47 |  |
| glow_berries | completo | cura | 755 |  |
| golden_apple | completo | cura | 47 |  |
| golden_carrot | completo | cura | 47 |  |
| honey_bottle | completo | cura | 573 |  |
| melon_slice | completo | cura | 47 |  |
| mushroom_stew | completo | cura | 47 |  |
| mutton | completo | cura | 47 |  |
| poisonous_potato | completo | cura | 47 |  |
| porkchop | completo | cura | 47 |  |
| potato | completo | cura | 47 |  |
| pufferfish | completo | cura | 47 |  |
| pumpkin_pie | completo | cura | 47 |  |
| rabbit | completo | cura | 47 |  |
| rabbit_stew | completo | cura | 47 |  |
| rotten_flesh | completo | cura | 47 |  |
| salmon | completo | cura | 47 |  |
| spider_eye | completo | cura | 47 |  |
| suspicious_stew | parcial | cura | 477 | o efeito guardado no item não é representado |
| sweet_berries | completo | cura | 477 |  |
| tropical_fish | completo | cura | 47 |  |
| milk_bucket | completo | defesa | 47 |  |

## poção

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| potion | completo |  | 47 |  |
| splash_potion | completo |  | 107 |  |
| lingering_potion | completo |  | 107 |  |

## munição

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| arrow | completo | distância | 47 |  |
| spectral_arrow | completo | distância | 107 |  |
| tipped_arrow | completo | distância | 107 |  |
| firework_rocket | completo | distância, mobilidade | 47 |  |

## arremesso

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| snowball | completo | distância, controle | 47 |  |
| egg | completo | distância | 47 |  |
| ender_pearl | completo | mobilidade | 47 |  |
| wind_charge | completo | mobilidade | 767 |  |
| ice_ball | parcial | distância, controle | 778 | dano, empurrão e congelamento são valores do projeto, não conferidos com a 26.4 |
| fire_charge | completo | controle | 47 |  |

## utilitário

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| shield | completo | defesa | 107 |  |
| end_crystal | completo | distância, controle | 107 |  |
| totem_of_undying | completo | defesa | 315 |  |
| bucket | completo |  | 47 |  |
| water_bucket | completo | mobilidade, controle | 47 |  |
| lava_bucket | completo | controle | 47 |  |
| powder_snow_bucket | completo | controle | 755 |  |

## diversos

| Item | Cobertura | Capacidades | Protocolo mínimo | Falta |
|---|---|---|---|---|
| blaze_rod | parcial | distância | 47 | sem comportamento modelado |
| goat_horn | parcial | mobilidade, controle | 759 | sem comportamento modelado |
| echo_shard | parcial | controle | 759 | sem comportamento modelado |
| feather | parcial | mobilidade | 47 | sem comportamento modelado |
| glistering_melon_slice | parcial | cura | 47 | sem comportamento modelado |
| phantom_membrane | parcial | defesa | 393 | sem comportamento modelado |
| nether_star | parcial | distância | 47 | sem comportamento modelado |
| bone | parcial | defesa | 47 | sem comportamento modelado |
| lightning_rod | parcial | distância | 755 | sem comportamento modelado |
| icicle | parcial | distância, controle | 778 | sem comportamento modelado |
