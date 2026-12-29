package mcnet

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/subtle"
	"crypto/x509"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"net"
	"net/netip"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ogudf/guilan/protocol"
)

// Options are read on every use, so they can change while running.
type Options struct {
	MOTD string // [color:text] markup
	// TabAvatars encrypts the connection of unverified players too, as clients
	// only draw the heads of the player list on encrypted connections. It needs
	// 1.20.5+ (766): older unverified players still see no heads.
	TabAvatars           bool
	MaxPlayers           int
	OnePerIP             bool
	LAN                  bool
	CompressionThreshold int // <0 disables
}

// Config wires a Listener.
type Config struct {
	Backend Backend
	Auth    Authenticator // nil = Offline
	Guard   Guard         // nil = NopGuard
	Options func() Options
	Log     *slog.Logger
	// ReusePort lets another process listen on the same port, to replace this
	// one without downtime (Linux). A taken port then fails instead of moving
	// to the next one.
	ReusePort bool
	// Resume, if set, vouches for a client that arrives transferred: it is let
	// in without the Guard's login limits. online says whether to verify it
	// with the Authenticator again.
	Resume func(ctx context.Context, name string, ip netip.Addr) (online, ok bool)
}

// skipAuthProtocol is 1.20.5.
const skipAuthProtocol = 766

var nameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)

// ValidName reports whether a player name is acceptable.
func ValidName(n string) bool { return nameRe.MatchString(n) }

const (
	loginTimeout = 30 * time.Second
	maxPending   = 512 // connections not yet in play
)

// Listener accepts Minecraft connections.
type Listener struct {
	cfg    Config
	ln     net.Listener
	key    *rsa.PrivateKey
	pubDER []byte
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	pending chan struct{}
	sched   *scheduler

	mu    sync.Mutex
	ips   map[netip.Addr]int // sessions holding a login slot
	conns map[net.Conn]struct{}
}

// Listen starts accepting on addr (":25565").
func Listen(addr string, cfg Config) (*Listener, error) {
	if cfg.Auth == nil {
		cfg.Auth = Offline{}
	}
	if cfg.Guard == nil {
		cfg.Guard = NopGuard{}
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	key, err := rsa.GenerateKey(rand.Reader, 1024) // size fixed by the protocol
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, err
	}
	var ln net.Listener
	if cfg.ReusePort {
		ln, err = listenShared(addr)
	} else {
		ln, err = listenFrom(addr)
	}
	if err != nil {
		return nil, err
	}
	l := &Listener{cfg: cfg, ln: ln, key: key, pubDER: der, pending: make(chan struct{}, maxPending),
		ips: map[netip.Addr]int{}, conns: map[net.Conn]struct{}{}}
	l.sched = &scheduler{log: cfg.Log}
	l.ctx, l.cancel = context.WithCancel(context.Background())
	l.wg.Add(2)
	go l.accept()
	go l.announce()
	return l, nil
}

// Threads reports the session group threads.
func (l *Listener) Threads() ThreadStats { return l.sched.stats() }

// Addr is the listening address.
func (l *Listener) Addr() net.Addr { return l.ln.Addr() }

// StopAccepting closes the listening socket; sessions continue.
func (l *Listener) StopAccepting() {
	l.cancel()
	l.ln.Close()
}

// Close stops accepting, waits up to timeout for sessions to flush, then cuts
// the remaining connections.
func (l *Listener) Close(timeout time.Duration) {
	l.StopAccepting()
	done := make(chan struct{})
	go func() { l.wg.Wait(); close(done) }()
	select {
	case <-done:
		return
	case <-time.After(timeout):
	}
	l.mu.Lock()
	for c := range l.conns {
		c.Close()
	}
	l.mu.Unlock()
	select {
	case <-done:
	case <-time.After(time.Second):
		l.cfg.Log.Warn("connections did not finish in time")
	}
}

func (l *Listener) accept() {
	defer l.wg.Done()
	for {
		c, err := l.ln.Accept()
		if err != nil {
			if l.ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			l.cfg.Log.Warn("accept", "err", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}
		ap, err := netip.ParseAddrPort(c.RemoteAddr().String())
		if err != nil {
			c.Close()
			continue
		}
		select {
		case l.pending <- struct{}{}:
		default:
			c.Close()
			continue
		}
		l.wg.Add(1)
		go l.handle(c, ap.Addr().Unmap().WithZone(""))
	}
}

func (l *Listener) handle(c net.Conn, ip netip.Addr) {
	var release sync.Once
	leavePending := func() { release.Do(func() { <-l.pending }) }
	l.mu.Lock()
	l.conns[c] = struct{}{}
	l.mu.Unlock()
	defer func() {
		if r := recover(); r != nil {
			l.cfg.Log.Error("panic in connection", "ip", ip, "panic", r, "stack", string(debug.Stack()))
		}
		leavePending()
		c.Close()
		l.mu.Lock()
		delete(l.conns, c)
		l.mu.Unlock()
		l.wg.Done()
	}()
	if l.cfg.Guard.Accept(ip).Action != Allow {
		return
	}
	defer l.cfg.Guard.Closed(ip)

	c.SetDeadline(time.Now().Add(loginTimeout))
	br := bufio.NewReader(c)
	if first, err := br.Peek(1); err != nil || first[0] == 0xfe { // legacy ping
		return
	}
	data, err := ReadFrame(br, -1, maxLoginSize)
	if err != nil {
		return
	}
	r := &protocol.Reader{B: data}
	id, version := r.VarInt(), r.VarInt()
	host := r.String(1024) // server address (may carry mod data)
	port := r.U16()
	next := r.VarInt()
	if r.Err != nil || id != 0 {
		return
	}
	switch next {
	case 1:
		l.status(c, br, ip, version)
	case 2, 3: // 3: arrived by transfer
		host, _, _ = strings.Cut(host, "\x00")
		l.login(c, br, ip, version, origin{host, port, next == 3}, leavePending)
	}
}

func (l *Listener) status(c net.Conn, br *bufio.Reader, ip netip.Addr, version int32) {
	if l.cfg.Guard.Status(ip).Action != Allow {
		return
	}
	c.SetDeadline(time.Now().Add(10 * time.Second))
	for requested := false; ; {
		data, err := ReadFrame(br, -1, 16)
		if err != nil {
			return
		}
		var w protocol.Writer
		switch {
		case data[0] == 0 && !requested:
			requested = true
			w.VarInt(0)
			w.String(l.statusJSON(version))
			if WriteFrame(c, w.B, -1) != nil {
				return
			}
		case data[0] == 1 && len(data) == 9:
			WriteFrame(c, data, -1) // pong echoes the payload
			return
		default:
			return
		}
	}
}

func (l *Listener) statusJSON(version int32) string {
	opt, info := l.cfg.Options(), l.cfg.Backend.Status()
	name := "1.9"
	if codec, ok := protocol.NewCodec(version); ok {
		name = codec.VersionName()
	} else if v := protocol.Versions(); len(v) > 0 {
		version = v[0]
	}
	limit := opt.MaxPlayers
	if limit <= 0 { // unlimited
		limit = info.Online + 1
	}
	sample := []map[string]string{}
	for _, p := range info.Sample {
		sample = append(sample, map[string]string{"name": p.Name, "id": p.UUID.String()})
	}
	b, _ := json.Marshal(map[string]any{
		"version":            map[string]any{"name": name, "protocol": version},
		"players":            map[string]any{"max": limit, "online": info.Online, "sample": sample},
		"description":        protocol.ParseMarkup(opt.MOTD),
		"enforcesSecureChat": false,
	})
	return string(b)
}

// claim takes the login slot of ip; it fails if onePerIP and it is taken.
func (l *Listener) claim(ip netip.Addr, onePerIP bool) (release func(), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if onePerIP && l.ips[ip] > 0 {
		return nil, false
	}
	l.ips[ip]++
	return sync.OnceFunc(func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.ips[ip]--; l.ips[ip] <= 0 {
			delete(l.ips, ip)
		}
	}), true
}

// origin is what the handshake said of a login.
type origin struct {
	host     string
	port     uint16
	transfer bool
}

func (l *Listener) login(c net.Conn, br *bufio.Reader, ip netip.Addr, version int32, from origin, leavePending func()) {
	refuse := func(w *bufio.Writer, threshold int, reason protocol.Text) {
		// Login disconnect (id 0, JSON string) is the same in every version.
		var pw protocol.Writer
		pw.VarInt(0)
		pw.String(reason.JSON())
		WriteFrame(w, pw.B, threshold)
		w.Flush()
	}
	bw := bufio.NewWriter(c)
	no := func(msg string) { refuse(bw, -1, protocol.C("red", msg)) }

	codec, ok := protocol.NewCodec(version)
	if !ok {
		no("Versão não suportada. Use o Minecraft 1.9 ou mais novo.")
		return
	}
	read := func() protocol.Packet {
		data, err := ReadFrame(br, -1, maxLoginSize)
		if err != nil {
			return nil
		}
		p, err := codec.Decode(protocol.StateLogin, data)
		if err != nil {
			return nil
		}
		return p
	}
	start, ok := read().(*protocol.LoginStart)
	if !ok {
		return
	}
	if !ValidName(start.Name) {
		no("Nome inválido. Use de 3 a 16 letras, números ou _.")
		return
	}
	var resumed, resumedOnline bool
	if from.transfer && l.cfg.Resume != nil {
		ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
		resumedOnline, resumed = l.cfg.Resume(ctx, start.Name, ip)
		cancel()
	}
	if !resumed {
		if v := l.cfg.Guard.LoginStart(ip, start.Name); v.Action != Allow {
			refuse(bw, -1, v.Reason)
			return
		}
	}
	releaseName, ok := l.cfg.Backend.ReserveName(start.Name)
	if !ok {
		no("Já existe um jogador online com esse nome.")
		return
	}
	owned := false
	defer func() {
		if !owned {
			releaseName()
		}
	}()
	opt := l.cfg.Options()
	releaseIP, ok := l.claim(ip, opt.OnePerIP)
	if !ok {
		no("Já há um jogador conectado a partir deste IP.")
		return
	}
	defer releaseIP()

	ctx, cancel := context.WithTimeout(l.ctx, 15*time.Second)
	defer cancel()
	fail := func(w *bufio.Writer, err error) {
		var k *KickError
		if errors.As(err, &k) {
			refuse(w, -1, k.Reason)
			return
		}
		l.cfg.Log.Warn("login failed", "name", start.Name, "ip", ip, "err", err)
		refuse(w, -1, protocol.C("red", "Não foi possível autenticar. Tente novamente."))
	}
	send := func(p protocol.Packet, threshold int) bool {
		frames, err := codec.Encode(protocol.StateLogin, p)
		if err != nil {
			l.cfg.Log.Error("encode", "err", err)
			return false
		}
		for _, f := range frames {
			if WriteFrame(bw, f, threshold) != nil {
				return false
			}
		}
		return bw.Flush() == nil
	}

	profile := Profile{Name: start.Name, UUID: protocol.OfflineUUID(start.Name)}
	begin := l.cfg.Auth.Begin
	if h, ok := l.cfg.Auth.(UUIDBeginner); ok {
		begin = func(ctx context.Context, name string, ip netip.Addr) (bool, error) {
			return h.BeginUUID(ctx, name, ip, start.UUID)
		}
	}
	if resumed && !resumedOnline {
		// It was logged in unverified: asking Mojang again could refuse it.
		begin = func(context.Context, string, netip.Addr) (bool, error) { return false, nil }
	}
	online, err := begin(ctx, start.Name, ip)
	if err != nil {
		fail(bw, err)
		return
	}
	conn := net.Conn(c)
	if o, ok := l.cfg.Auth.(OfflineProfiler); ok && !online {
		p, err := o.OfflineProfile(ctx, start.Name, ip)
		if err != nil {
			fail(bw, err)
			return
		}
		if !strings.EqualFold(p.Name, start.Name) || !ValidName(p.Name) {
			return
		}
		p.Online = false
		profile = p
	}
	// encrypt switches the connection to AES/CFB8. Nothing may be buffered: it
	// would have been read in clear text.
	encrypt := func(decKey, decIV, encKey, encIV []byte) bool {
		dec, err1 := aes.NewCipher(decKey)
		enc, err2 := aes.NewCipher(encKey)
		if err1 != nil || err2 != nil || len(decIV) != 16 || len(encIV) != 16 || br.Buffered() != 0 {
			return false
		}
		conn = &encryptedConn{Conn: c,
			r: cipher.StreamReader{S: NewCFB8(dec, decIV, true), R: c},
			w: cipher.StreamWriter{S: NewCFB8(enc, encIV, false), W: c}}
		br, bw = bufio.NewReader(conn), bufio.NewWriter(conn)
		return true
	}
	// Encryption without authentication, only for the heads of the player list.
	headsOnly := !online && opt.TabAvatars && version >= skipAuthProtocol
	encrypted := online || headsOnly
	var request []byte
	var finish keyFinish
	exchange, newStyle := codec.(keyExchanger)
	if encrypted && newStyle {
		if request, finish, err = exchange.StartKeyExchange(start.Name, online); err != nil {
			fail(bw, err)
			return
		}
	}
	// verified checks what Mojang answered.
	verified := func(digest string) bool {
		if !online {
			return true
		}
		if profile, err = l.cfg.Auth.Verify(ctx, start.Name, digest, ip); err != nil {
			fail(bw, err)
			return false
		}
		profile.Online = true
		// Mojang's spelling may differ in case only; anything else is bogus.
		return ValidName(profile.Name)
	}
	switch {
	case encrypted && request != nil: // 26.4+
		raw := func(data []byte) bool { return WriteFrame(bw, data, -1) == nil && bw.Flush() == nil }
		if !raw(request) {
			return
		}
		answer, err := ReadFrame(br, -1, maxLoginSize)
		if err != nil {
			return
		}
		digest, keys, enable, err := finish(answer)
		if err != nil || !verified(digest) || !raw(enable) {
			return
		}
		applied, err := ReadFrame(br, -1, maxLoginSize)
		if err != nil || !exchange.OptionsApplied(applied) || !encrypt(keys.DecryptKey, keys.DecryptIV, keys.EncryptKey, keys.EncryptIV) {
			return
		}
	case encrypted:
		token := make([]byte, 4)
		rand.Read(token)
		if !send(&protocol.EncryptionRequest{PublicKey: l.pubDER, VerifyToken: token, SkipAuth: !online}, -1) {
			return
		}
		resp, ok := read().(*protocol.EncryptionResponse)
		if !ok {
			return
		}
		secret, err1 := rsa.DecryptPKCS1v15(nil, l.key, resp.SharedSecret)
		// 1.19-1.19.2 clients with a chat key sign the token instead (the codec
		// leaves it nil); hasJoined still authenticates them.
		tokenOK := resp.VerifyToken == nil && (version == 759 || version == 760)
		if resp.VerifyToken != nil {
			got, err := rsa.DecryptPKCS1v15(nil, l.key, resp.VerifyToken)
			tokenOK = err == nil && subtle.ConstantTimeCompare(got, token) == 1
		}
		if err1 != nil || len(secret) != 16 || !tokenOK {
			return
		}
		if !encrypt(secret, secret, secret, secret) || !verified(ServerHash("", secret, l.pubDER)) {
			return
		}
	}
	threshold := opt.CompressionThreshold
	if threshold >= 0 {
		if !send(&protocol.SetCompression{Threshold: int32(threshold)}, -1) {
			return
		}
	} else {
		threshold = -1
	}
	// 26.4+: the threshold only applies after Login Acknowledged.
	loginThreshold := threshold
	if late, ok := codec.(lateCompressor); ok && late.CompressionAfterLoginAck() {
		loginThreshold = -1
	}
	if !send(&protocol.LoginSuccess{UUID: profile.UUID, Name: profile.Name, Properties: profile.Properties}, loginThreshold) {
		return
	}
	var early []protocol.Packet
	if codec.HasConfigPhase() {
		var done bool
		if early, done = configure(conn, br, bw, codec, loginThreshold, threshold); !done {
			return
		}
	}

	s := &Session{conn: c, codec: codec, w: conn, br: br, ip: ip, host: from.host, port: from.port, resumed: resumed, encrypted: encrypted, threshold: threshold, log: l.cfg.Log,
		raw: make(chan []byte, rawQueue), out: make(chan protocol.Packet, outQueue), wire: make(chan []byte, writeQueue),
		done: make(chan struct{}), detached: make(chan struct{})}
	s.use.since = time.Now()
	c.SetDeadline(time.Time{})
	written := make(chan struct{})
	go func() { defer close(written); s.writeLoop() }()
	defer func() { <-written }()
	defer s.Close()

	recv, err := l.cfg.Backend.Join(s, profile, releaseName)
	if err != nil {
		var k *KickError
		if errors.As(err, &k) {
			refusal, err := codec.Encode(protocol.StatePlay, &protocol.Disconnect{Reason: k.Reason})
			var buf bytes.Buffer
			for _, f := range refusal {
				WriteFrame(&buf, f, threshold)
			}
			if err == nil {
				s.wire <- buf.Bytes()
			}
			close(s.wire)
			<-written
		}
		return
	}
	owned = true
	leavePending()
	s.recv.CompareAndSwap(nil, &recv)
	// Settings sent during configuration; no group owns the session yet.
	for _, p := range early {
		if recv.Filter(p) {
			recv.Packet(p)
		}
	}
	l.sched.assign(s, false)
	defer func() { <-s.detached }()
	defer s.Close()
	l.cfg.Guard.Joined(s)
	s.readLoop()
}

// configure runs the 1.20.2+ configuration phase for codecs that have one.
func configure(conn net.Conn, br *bufio.Reader, bw *bufio.Writer, codec protocol.Codec, loginThreshold, threshold int) ([]protocol.Packet, bool) {
	// The last of each is kept and delivered once the player exists.
	var settings, brand protocol.Packet
	readThreshold := loginThreshold
	wait := func(state protocol.State, done func(protocol.Packet) bool) bool {
		for range 64 { // settings, plugin messages, known packs...
			data, err := ReadFrame(br, readThreshold, maxPlaySize)
			if err != nil {
				return false
			}
			p, err := codec.Decode(state, data)
			if err != nil {
				return false
			}
			switch v := p.(type) {
			case *protocol.ClientSettings:
				settings = v
			case *protocol.PluginMessage:
				if v.Channel == "minecraft:brand" {
					brand = v
				}
			}
			if p != nil && done(p) {
				return true
			}
		}
		return false
	}
	send := func(p protocol.Packet) bool {
		frames, err := codec.Encode(protocol.StateConfig, p)
		if err != nil {
			return false
		}
		for _, f := range frames {
			if WriteFrame(bw, f, threshold) != nil {
				return false
			}
		}
		return bw.Flush() == nil
	}
	ok := wait(protocol.StateLogin, func(p protocol.Packet) bool {
		_, ok := p.(*protocol.LoginAcknowledged)
		if ok {
			readThreshold = threshold
		}
		return ok
	}) &&
		send(&protocol.ConfigStart{}) && send(&protocol.ConfigFinish{}) &&
		wait(protocol.StateConfig, func(p protocol.Packet) bool { _, ok := p.(*protocol.ConfigFinishAck); return ok })
	var early []protocol.Packet
	for _, p := range []protocol.Packet{settings, brand} {
		if p != nil {
			early = append(early, p)
		}
	}
	return early, ok
}

type encryptedConn struct {
	net.Conn
	r cipher.StreamReader
	w cipher.StreamWriter
}

func (e *encryptedConn) Read(b []byte) (int, error)  { return e.r.Read(b) }
func (e *encryptedConn) Write(b []byte) (int, error) { return e.w.Write(b) }

// ServerHash is Minecraft's signed hexadecimal SHA-1 used by hasJoined.
func ServerHash(serverID string, secret, pubDER []byte) string {
	h := sha1.New()
	h.Write([]byte(serverID))
	h.Write(secret)
	h.Write(pubDER)
	sum := h.Sum(nil)
	n := new(big.Int).SetBytes(sum)
	if sum[0]&0x80 != 0 {
		n.Sub(n, new(big.Int).Lsh(big.NewInt(1), 160))
	}
	return n.Text(16)
}

// Optional codec behaviour introduced by 26.4.
type (
	keyFinish = func(response []byte) (digest string, keys sessionKeys, enable []byte, err error)

	sessionKeys = struct{ DecryptKey, DecryptIV, EncryptKey, EncryptIV []byte }

	keyExchanger interface {
		// StartKeyExchange returns a nil request for versions that use
		// Encryption Request.
		StartKeyExchange(name string, authenticate bool) (request []byte, finish keyFinish, err error)
		OptionsApplied(frame []byte) bool
	}

	lateCompressor interface{ CompressionAfterLoginAck() bool }
)

// listenFrom listens on addr or, while its port is taken, on the next one, so
// the server gets the lowest free port from the configured one.
func listenFrom(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if !errors.Is(err, syscall.EADDRINUSE) {
		return ln, err
	}
	host, service, splitErr := net.SplitHostPort(addr)
	port, convErr := strconv.Atoi(service)
	if splitErr != nil || convErr != nil || port == 0 {
		return nil, err
	}
	for port++; port <= 65535 && errors.Is(err, syscall.EADDRINUSE); port++ {
		ln, err = net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	}
	return ln, err
}
