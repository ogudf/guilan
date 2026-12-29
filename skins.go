package guilan

import (
	"context"
	"log/slog"
	"net/netip"

	"github.com/ogudf/guilan/auth"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// nickSkins lets anyone in, like mcnet.Offline, wearing the skin of the
// original account with the same nick.
type nickSkins struct {
	mcnet.Offline
	skins *auth.Skins
}

func newNickSkins(cfg auth.MojangConfig, log *slog.Logger) nickSkins {
	return nickSkins{skins: auth.NewSkins(auth.NewMojang(cfg), log)}
}

// OfflineProfile implements mcnet.OfflineProfiler. A failed lookup just means
// the default skin.
func (n nickSkins) OfflineProfile(ctx context.Context, name string, _ netip.Addr) (mcnet.Profile, error) {
	return mcnet.Profile{Name: name, UUID: protocol.OfflineUUID(name),
		Properties: n.skins.Resolve(ctx, name, nil)}, nil
}
