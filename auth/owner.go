package auth

import (
	"context"
	"encoding/hex"
	"strings"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// Invite reports whether p is a verified original player without a password,
// who must be invited to register on every join.
func (a *Accounts) Invite(ctx context.Context, p mcnet.Profile) (bool, error) {
	if !p.Online {
		return false, nil
	}
	acc, found, err := a.store.account(ctx, p.Name)
	if err != nil {
		return false, err
	}
	return !found || acc.PremiumID != hex.EncodeToString(p.UUID[:]), nil
}

const usageChange = "Use /senha <nova> <nova>"

// Owner handles "/registrar <senha> <senha>" and "/senha <nova> <nova>" of a
// Mojang verified player. It blocks, and the line must never be logged.
func (a *Accounts) Owner(ctx context.Context, p mcnet.Profile, line string) Reply {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return Reply{}
	}
	cmd := strings.ToLower(fields[0])
	if cmd != "/registrar" && cmd != "/senha" {
		return Reply{}
	}
	if !p.Online {
		return red("Só quem entra pela conta original pode fazer isso.")
	}
	usage := usageRegister
	if cmd == "/senha" {
		usage = usageChange
	}
	if msg := checkPassword(p.Name, usage, fields[1:]); msg != "" {
		return red(msg)
	}
	invite, err := a.Invite(ctx, p)
	switch {
	case err != nil:
		return a.fail(p.Name, err)
	case invite && cmd == "/senha":
		return red("Você ainda não tem senha. " + usageRegister)
	case !invite && cmd == "/registrar":
		return red("Você já tem senha. " + usageChange)
	}
	h, err := a.hashPassword(ctx, fields[1])
	if err != nil {
		return a.fail(p.Name, err)
	}
	if err := a.store.saveOwner(ctx, p.Name, h, hex.EncodeToString(p.UUID[:])); err != nil {
		return a.fail(p.Name, err)
	}
	a.log.Info("password saved", "nick", p.Name)
	return Reply{Message: protocol.C("green", "Senha salva. Ela vale para este nick em clientes não originais."), Registered: true}
}
