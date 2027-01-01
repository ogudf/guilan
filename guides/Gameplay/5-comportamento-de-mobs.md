# 5. Comportamento de mobs

`guilan/mobs` traz comportamentos prontos para as entidades do [guia Entidades](1-entidades.md). Tudo roda na goroutine do mundo.

## Perseguidor

`Chaser` caça o jogador mais próximo dentro de uma área e bate nele. `Hit` é obrigatório.

```go
func guarda(w *server.World) *server.Entity {
	casa := protocol.Vec3{X: 10.5, Y: 65, Z: 10.5}
	e := w.Spawn(server.NewEntity(data.EntityZombie, protocol.Location{Vec3: casa}))
	mobs.Chaser{
		Area:    world.AABB{Min: protocol.Vec3{X: 2, Y: 60, Z: 2}, Max: protocol.Vec3{X: 20, Y: 70, Z: 20}},
		Home:    casa,
		Speed:   0.15,
		Recover: true, // cura quando não há alvo
		Name:    protocol.C("red", "Guarda"),
		Hit: func(mob *server.Entity, alvo *server.Player) {
			alvo.Damage(2, mob)
			alvo.Knockback(mob.Location().Vec3, 0.4)
		},
	}.Start(e)
	return e
}
```

Com `guilan/combat`, use `c.Hurt` dentro de `Hit`, para a armadura valer. `Target` filtra quem é caçado.

## Renascer

```go
func reporGuarda(w *server.World) (parar func()) {
	return mobs.Respawn(w, 10*server.TickRate, func() *server.Entity {
		e := guarda(w)
		e.OnAttack = func(ev *server.InteractEvent) { e.Damage(4, ev.Player.Entity) }
		return e
	})
}
```

## Caminho fixo

`Follow` leva a entidade por pontos em linha reta, ignorando paredes. Serve para esteiras, desfiles e ondas de defesa.

```go
func carregador(w *server.World) {
	ida := protocol.Vec3{X: -10.5, Y: 65, Z: 0.5}
	volta := protocol.Vec3{X: -10.5, Y: 65, Z: 15.5}
	e := w.Spawn(server.NewEntity(data.EntityVillager, protocol.Location{Vec3: ida}))
	e.Invulnerable = true
	var andar func()
	andar = func() { mobs.Follow(e, 0.1, []protocol.Vec3{volta, ida}, andar) }
	andar()
}
```

`mobs.HealthTag(e, nome)` escreve nome e vida sobre uma entidade.

## Juntando

```go
func setupMobs(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	reporGuarda(w)
	carregador(w)
	return nil
}
```
