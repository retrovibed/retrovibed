package wireguardx

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/atomicx"
	"github.com/retrovibed/retrovibed/retroapi/backoffx"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/shallows/dnscache"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/netx"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"golang.org/x/text/encoding/unicode"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

const (
	DefaultMTU = 1420
)

func DefaultDialer(wgnet *netstack.Net, cache dnscache.Resolver) netx.Dialer {
	if wgnet != nil {
		return dnscache.NewDialer(cache, wgnet)
	}

	return dnscache.NewDialer(cache, &net.Dialer{})
}

func DefaultResolver(d netx.Dialer) *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial:     d.DialContext,
	}
}

// TunnelResolver resolves hosts inside the tunnel using the dns over https endpoint, without one the queries are sent to
// the dns servers of the configuration for the address families the tunnel has.
func TunnelResolver(d netx.Dialer, c *Config, doh string) dnscache.Endpoint {
	if stringsx.Blank(doh) && len(c.Interface.DNS) > 0 {
		return dnscache.NewDNS(
			d,
			slicesx.MapTransform(func(a netip.Addr) string { return a.String() }, c.Interface.DNS...),
			dnscache.DNSOptionInterfaces(c.Interface.Addresses...),
		)
	}

	return dnscache.NewDoH(stringsx.First(doh, dnscache.DefaultDoHEndpoint), d)
}

type ParseError struct {
	why      string
	offender string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%s: %q", e.why, e.offender)
}

func parseIPCidr(s string) (netip.Prefix, error) {
	ipcidr, err := netip.ParsePrefix(s)
	if err == nil {
		return ipcidr, nil
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, &ParseError{"Invalid IP address: ", s}
	}
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

func parseEndpoint(s string) (*Endpoint, error) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return nil, &ParseError{"Missing port from endpoint", s}
	}
	host, portStr := s[:i], s[i+1:]
	if len(host) < 1 {
		return nil, &ParseError{"Invalid endpoint host", host}
	}
	port, err := parsePort(portStr)
	if err != nil {
		return nil, err
	}
	hostColon := strings.IndexByte(host, ':')
	if host[0] == '[' || host[len(host)-1] == ']' || hostColon > 0 {
		err := &ParseError{"Brackets must contain an IPv6 address", host}
		if len(host) > 3 && host[0] == '[' && host[len(host)-1] == ']' && hostColon > 0 {
			end := len(host) - 1
			if i := strings.LastIndexByte(host, '%'); i > 1 {
				end = i
			}
			maybeV6, err2 := netip.ParseAddr(host[1:end])
			if err2 != nil || !maybeV6.Is6() {
				return nil, err
			}
		} else {
			return nil, err
		}
		host = host[1 : len(host)-1]
	}
	return &Endpoint{host, port}, nil
}

func parseMTU(s string) (uint16, error) {
	m, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if m < 576 || m > 65535 {
		return 0, &ParseError{"Invalid MTU", s}
	}
	return uint16(m), nil
}

func parsePort(s string) (uint16, error) {
	m, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if m < 0 || m > 65535 {
		return 0, &ParseError{"Invalid port", s}
	}
	return uint16(m), nil
}

func parsePersistentKeepalive(s string) (uint16, error) {
	if s == "off" {
		return 0, nil
	}
	m, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if m < 0 || m > 65535 {
		return 0, &ParseError{"Invalid persistent keepalive", s}
	}
	return uint16(m), nil
}

func parseTableOff(s string) (bool, error) {
	switch s {
	case "off":
		return true, nil
	case "auto", "main":
		return false, nil
	}
	_, err := strconv.ParseUint(s, 10, 32)
	return false, err
}

func parseKeyBase64(s string) (*Key, error) {
	k, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, &ParseError{fmt.Sprintf("Invalid key: %v", err), s}
	}
	if len(k) != KeyLength {
		return nil, &ParseError{"Keys must decode to exactly 32 bytes", s}
	}
	var key Key
	copy(key[:], k)
	return &key, nil
}

func splitList(s string) ([]string, error) {
	var out []string
	for _, split := range strings.Split(s, ",") {
		trim := strings.TrimSpace(split)
		if len(trim) == 0 {
			return nil, &ParseError{"Two commas in a row", s}
		}
		out = append(out, trim)
	}
	return out, nil
}

type parserState int

const (
	inInterfaceSection parserState = iota
	inPeerSection
	notInASection
)

func (conf *Config) maybeAddPeer(p *Peer) {
	if p != nil {
		conf.Peers = append(conf.Peers, *p)
	}
}

// Statistics is a point-in-time snapshot of WireGuard device state.
type Statistics struct {
	Timestamp         time.Time
	PeerKey           string
	Endpoint          string // where the device sends to, ie. the endpoint of the config until the peer roams.
	ListenPort        uint16
	KeepaliveInterval uint64
	TXBytes           uint64
	RXBytes           uint64
	LastHandshakeSec  int64
}

// Snapshot reads the current device state via UAPI.
func Snapshot(dev *device.Device) (Statistics, error) {
	uapiData, err := dev.IpcGet()
	if err != nil {
		return Statistics{}, fmt.Errorf("failed to read internal device memory: %w", err)
	}

	s := Statistics{Timestamp: time.Now()}
	scanner := bufio.NewScanner(strings.NewReader(uapiData))
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		if !ok {
			continue
		}
		switch key {
		case "public_key":
			s.PeerKey = value
		case "endpoint":
			s.Endpoint = value
		case "listen_port":
			s.ListenPort = uint16(errorsx.Zero(strconv.ParseUint(value, 10, 16)))
		case "tx_bytes":
			s.TXBytes = errorsx.Zero(strconv.ParseUint(value, 10, 64))
		case "rx_bytes":
			s.RXBytes = errorsx.Zero(strconv.ParseUint(value, 10, 64))
		case "last_handshake_time_sec":
			s.LastHandshakeSec = errorsx.Zero(strconv.ParseInt(value, 10, 64))
		case "persistent_keepalive_interval":
			s.KeepaliveInterval = errorsx.Zero(strconv.ParseUint(value, 10, 64))
		}
	}

	return s, nil
}

// Diagnostic prints the current device state to w.
func Diagnostic(w io.Writer, dev *device.Device, healthchecks *atomic.Uint64) error {
	s, err := Snapshot(dev)
	if err != nil {
		return err
	}

	errorsx.Zero(fmt.Fprintln(w, "=== WireGuard Engine Internal Diagnostics ==="))
	if s.PeerKey == "" {
		errorsx.Zero(fmt.Fprintln(w, "Status: INACTIVE - No peer configurations loaded in memory."))
		return nil
	}

	errorsx.Zero(fmt.Fprintf(w, "Peer      : '%s'\n", s.PeerKey))
	errorsx.Zero(fmt.Fprintf(w, "Endpoint  : '%s'\n", s.Endpoint))
	errorsx.Zero(fmt.Fprintf(w, "Keepalive : %ds\n", s.KeepaliveInterval))
	errorsx.Zero(fmt.Fprintf(w, "Data Sent : %d bytes\n", s.TXBytes))
	errorsx.Zero(fmt.Fprintf(w, "Data Recv : %d bytes\n", s.RXBytes))
	errorsx.Zero(fmt.Fprintf(w, "Failing   : %d checks\n", healthchecks.Load()))

	if s.LastHandshakeSec == 0 {
		errorsx.Zero(fmt.Fprintln(w, "Handshake:  NEVER COMPLETED (Tunnel initializing or completely blocked)"))
		errorsx.Zero(fmt.Fprintln(w, "Conclusion: Server rate-limiting or firewall block is active."))
		return nil
	}

	elapsed := time.Now().Unix() - s.LastHandshakeSec
	errorsx.Zero(fmt.Fprintf(w, "Last Sync:  %d seconds ago\n", elapsed))

	errorsx.Zero(fmt.Fprintln(w, "--- Analysis ---"))
	if s.TXBytes > 0 && s.RXBytes == 0 {
		errorsx.Zero(fmt.Fprintln(w, "Alert:      Unbalanced Pipe (Data leaving host, but server dropping response)"))
		errorsx.Zero(fmt.Fprintln(w, "Conclusion: VPN active block / rate limit signature matched."))
	} else if elapsed > 180 {
		errorsx.Zero(fmt.Fprintln(w, "Alert:      Stale Handshake (Exceeded 3-minute protocol window)"))
		errorsx.Zero(fmt.Fprintln(w, "Conclusion: Connection dropped by remote endpoint."))
	} else {
		errorsx.Zero(fmt.Fprintln(w, "Status:     Healthy (Bidirectional data flow and valid handshakes)"))
	}

	return nil
}

type healthcheck func() (time.Duration, error)
type autohealoptions struct {
	diagnostic   io.Writer
	ondead       func(Statistics)
	tunnel       *Diagnostics
	expiry       time.Duration
	max          time.Duration
	healthchecks []healthcheck
	failed       *atomic.Uint64
}

// Option configures Autoheal behaviour.
type Option func(*autohealoptions)

// WithDiagnostic prints the device diagnostic to w on each polling interval.
// By default diagnostics are discarded.
func WithDiagnostic(w io.Writer) Option {
	return func(o *autohealoptions) {
		o.diagnostic = w
	}
}

// WithOnDead calls fn with the statistics of the tunnel each time it is declared dead, before it is recovered.
// use it to record what the process was doing leading up to the drop.
func WithOnDead(fn func(Statistics)) Option {
	return func(o *autohealoptions) {
		o.ondead = fn
	}
}

// WithFailures allows overriding failures.
func WithFailures(w *atomic.Uint64) Option {
	return func(o *autohealoptions) {
		o.failed = w
	}
}

// WithTunnelDiagnostics counts the traffic crossing the tunnel device with d, see WrapTunnel.
func WithTunnelDiagnostics(d *Diagnostics) Option {
	return func(o *autohealoptions) {
		o.tunnel = d
	}
}

// WrapTunnel applies the options that count the traffic of the tunnel device to d, use the result in place of d.
func WrapTunnel(d tun.Device, options ...Option) tun.Device {
	return langx.Clone(autohealoptions{}, options...).tunnel.Wrap(d)
}

// WithExpiry sets how long to wait for a handshake after a start or recovery before declaring the tunnel dead.
// non-positive values are ignored so a zero configuration keeps the default.
func WithExpiry(d time.Duration) Option {
	return func(o *autohealoptions) {
		o.expiry = langx.FirstNonZero(max(d, 0), o.expiry)
	}
}

// WithMax sets the cap the settle window backs off to between recoveries.
// non-positive values are ignored so a zero configuration keeps the previous value.
func WithMax(d time.Duration) Option {
	return func(o *autohealoptions) {
		o.max = langx.FirstNonZero(max(d, 0), o.max)
	}
}

func WithHealthcheck(checks ...healthcheck) Option {
	return func(o *autohealoptions) {
		o.healthchecks = append(o.healthchecks, checks...)
	}
}

type autohealState struct {
	prev         Statistics
	attempt      int
	lastRecovery time.Time
	backoff      backoffx.Strategy // settle window by attempt.
}

const (
	defaultExpiry = 185 * time.Second
	defaultMax    = 30 * time.Minute
)

// newSettleBackoff starts at expiry and doubles with each failed recovery up to max, never below expiry.
func newSettleBackoff(expiry, max time.Duration) backoffx.Strategy {
	return backoffx.New(
		backoffx.Exponential(expiry),
		backoffx.Maximum(max),
		backoffx.Minimum(expiry),
	)
}

func newAutohealState(opts autohealoptions) autohealState {
	return autohealState{
		lastRecovery: time.Now(),
		backoff:      newSettleBackoff(langx.FirstNonZero(opts.expiry, defaultExpiry), langx.FirstNonZero(opts.max, defaultMax)),
	}
}

// reset records the recovery timestamp, clears the stateful baseline, and
// increments attempt so the backoff grows before the next check.
func (a *autohealState) reset() {
	a.lastRecovery = time.Now()
	a.prev = Statistics{}
	a.attempt++
}

func (a *autohealState) needsRecovery(curr Statistics) bool {
	if curr.PeerKey == "" {
		return false
	}

	// settle window, give the start or the last recovery time to handshake before judging again.
	settle := a.backoff.Backoff(a.attempt)
	if time.Since(a.lastRecovery) < settle {
		return false
	}

	// keepalive configured but no handshake since the last recovery/start for longer than the expiry → tunnel dropped.
	// a recovery that never handshakes is retried, the polling backoff spaces the attempts.
	if curr.KeepaliveInterval > 0 &&
		time.Duration(time.Now().Unix()-max(curr.LastHandshakeSec, a.lastRecovery.Unix()))*time.Second > settle {
		return true
	}

	// tx growing, rx frozen across two snapshots → server dropping responses
	if curr.TXBytes > a.prev.TXBytes && curr.RXBytes == a.prev.RXBytes && a.prev.RXBytes > 0 {
		return true
	}

	return false
}

// Autoheal monitors the WireGuard device and attempts Down/Up recovery when
// the tunnel appears dead. The backoff strategy controls polling frequency;
// attempt resets to 0 on a healthy check and grows on recovery triggers.
func Autoheal(ctx context.Context, dev *device.Device, b backoffx.Strategy, options ...Option) {
	opts := langx.Clone(autohealoptions{diagnostic: io.Discard, ondead: func(Statistics) {}, failed: atomicx.Uint64(0)}, options...)
	state := newAutohealState(opts)

	go healthchecks(ctx, time.Minute, opts.failed, opts.healthchecks...)

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(b.Backoff(state.attempt)):
		}

		curr, err := Snapshot(dev)
		if err != nil {
			log.Println("wireguard autoheal: snapshot failed:", err)
			state.attempt++
			continue
		}

		errorsx.Log(Diagnostic(opts.diagnostic, dev, opts.failed))

		switch {
		case state.needsRecovery(curr):
			log.Println("wireguard autoheal: tunnel dead, initiating recovery")
			opts.ondead(curr)

			if err := errorsx.Compact(dev.Down(), dev.Up()); err != nil {
				log.Println("wireguard autoheal: recovery failed:", err)
				continue
			}

			state.reset()
		// a handshake alone isn't recovery, the vpn answers handshakes while dropping data. rx has to have grown since the previous snapshot.
		case curr.LastHandshakeSec > state.lastRecovery.Unix() && state.prev.RXBytes > 0 && curr.RXBytes > state.prev.RXBytes:
			if state.attempt > 0 {
				log.Println("wireguard autoheal: tunnel recovered after", state.attempt, "attempts")
			}
			state.attempt = 0
			// else: post-recovery settle window, leave attempt unchanged
		}

		state.prev = curr
	}
}

func FormatIPCSet(wcfg *Config) (ipcsets []string) {
	for _, peer := range wcfg.Peers {
		// ensure host is converted to an ip address.
		peer.Endpoint.Host = langx.FirstNonZero(errorsx.Zero(net.ResolveIPAddr("ip", peer.Endpoint.Host)).String(), peer.Endpoint.Host)
		ipcset := fmt.Sprintf("private_key=%x\n", wcfg.Interface.PrivateKey)
		ipcset += fmt.Sprintf("public_key=%x\n", peer.PublicKey)
		ipcset += fmt.Sprintf("preshared_key=%x\n", peer.PresharedKey)
		ipcset += fmt.Sprintf("endpoint=%s\n", peer.Endpoint.String())
		ipcset += fmt.Sprintf("persistent_keepalive_interval=%d\n", peer.PersistentKeepalive)

		for _, ip := range peer.AllowedIPs {
			ipcset += fmt.Sprintf("allowed_ip=%s\n", ip.String())
		}

		ipcsets = append(ipcsets, ipcset)
	}

	return ipcsets
}

func ConfigDirectory(rels ...string) string {
	return userx.DefaultConfigDir(userx.DefaultRelRoot(), "wireguard.d", filepath.Join(rels...))
}

func Parse(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return FromWgQuick(string(raw), "retrovibed")
}

func FromWgQuick(s, name string) (_ *Config, err error) {
	// if !TunnelNameIsValid(name) {
	// 	return nil, &ParseError{fmt.Sprintf("Tunnel name is not valid"), name}
	// }
	lines := strings.Split(s, "\n")
	parserState := notInASection
	conf := Config{Name: name}
	sawPrivateKey := false
	var peer *Peer
	for _, line := range lines {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		lineLower := strings.ToLower(line)
		if len(line) == 0 {
			continue
		}
		if lineLower == "[interface]" {
			conf.maybeAddPeer(peer)
			parserState = inInterfaceSection
			continue
		}
		if lineLower == "[peer]" {
			conf.maybeAddPeer(peer)
			peer = &Peer{}
			parserState = inPeerSection
			continue
		}
		if parserState == notInASection {
			return nil, &ParseError{why: "Line must occur in a section", offender: line}
		}
		equals := strings.IndexByte(line, '=')
		if equals < 0 {
			return nil, &ParseError{why: "Config key is missing an equals separator", offender: line}
		}
		key, val := strings.TrimSpace(lineLower[:equals]), strings.TrimSpace(line[equals+1:])
		if len(val) == 0 {
			return nil, &ParseError{why: "Key must have a value", offender: line}
		}
		switch parserState {
		case inInterfaceSection:
			switch key {
			case "privatekey":
				k, err := parseKeyBase64(val)
				if err != nil {
					return nil, err
				}
				conf.Interface.PrivateKey = *k
				sawPrivateKey = true
			case "listenport":
				p, err := parsePort(val)
				if err != nil {
					return nil, err
				}
				conf.Interface.ListenPort = p
			case "mtu":
				m, err := parseMTU(val)
				if err != nil {
					return nil, err
				}
				conf.Interface.MTU = m
			case "address":
				addresses, err := splitList(val)
				if err != nil {
					return nil, err
				}
				for _, address := range addresses {
					a, err := parseIPCidr(address)
					if err != nil {
						return nil, err
					}
					conf.Interface.Addresses = append(conf.Interface.Addresses, a)
				}
			case "dns":
				addresses, err := splitList(val)
				if err != nil {
					return nil, err
				}
				for _, address := range addresses {
					a, err := netip.ParseAddr(address)
					if err != nil {
						conf.Interface.DNSSearch = append(conf.Interface.DNSSearch, address)
					} else {
						conf.Interface.DNS = append(conf.Interface.DNS, a)
					}
				}
			case "preup":
				conf.Interface.PreUp = val
			case "postup":
				conf.Interface.PostUp = val
			case "predown":
				conf.Interface.PreDown = val
			case "postdown":
				conf.Interface.PostDown = val
			case "table":
				tableOff, err := parseTableOff(val)
				if err != nil {
					return nil, err
				}
				conf.Interface.TableOff = tableOff
			default:
				return nil, &ParseError{why: "Invalid key for [Interface] section", offender: key}
			}
		case inPeerSection:
			switch key {
			case "publickey":
				k, err := parseKeyBase64(val)
				if err != nil {
					return nil, err
				}
				peer.PublicKey = *k
			case "presharedkey":
				k, err := parseKeyBase64(val)
				if err != nil {
					return nil, err
				}
				peer.PresharedKey = *k
			case "allowedips":
				addresses, err := splitList(val)
				if err != nil {
					return nil, err
				}
				for _, address := range addresses {
					a, err := parseIPCidr(address)
					if err != nil {
						return nil, err
					}
					peer.AllowedIPs = append(peer.AllowedIPs, a)
				}
			case "persistentkeepalive":
				p, err := parsePersistentKeepalive(val)
				if err != nil {
					return nil, err
				}
				peer.PersistentKeepalive = p
			case "endpoint":
				e, err := parseEndpoint(val)
				if err != nil {
					return nil, err
				}
				peer.Endpoint = *e
			default:
				return nil, &ParseError{why: "Invalid key for [Peer] section", offender: key}
			}
		}
	}
	conf.maybeAddPeer(peer)

	if !sawPrivateKey {
		return nil, &ParseError{why: "An interface must have a private key", offender: "[none specified]"}
	}
	for _, p := range conf.Peers {
		if p.PublicKey.IsZero() {
			return nil, &ParseError{why: "All peers must have public keys", offender: "[none specified]"}
		}
	}

	return &conf, nil
}

func FromWgQuickWithUnknownEncoding(s, name string) (*Config, error) {
	c, firstErr := FromWgQuick(s, name)
	if firstErr == nil {
		return c, nil
	}
	for _, encoding := range unicode.All {
		decoded, err := encoding.NewDecoder().String(s)
		if err == nil {
			c, err := FromWgQuick(decoded, name)
			if err == nil {
				return c, nil
			}
		}
	}
	return nil, firstErr
}

// PacketDialerAdapter adapts wnet's UDP listening to the
// ListenPacket(ctx, network, address string) (net.PacketConn, error) shape
// (e.g. wnetruntime.PacketDialer).
func PacketDialerAdapter(wnet *netstack.Net) packetdialer {
	return packetdialer{Net: wnet}
}

type packetdialer struct {
	*netstack.Net
}

func (t packetdialer) ListenPacket(ctx context.Context, network, address string) (net.PacketConn, error) {
	host, portstr, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}

	port, err := strconv.Atoi(portstr)
	if err != nil {
		return nil, err
	}

	return t.ListenUDP(&net.UDPAddr{IP: net.ParseIP(host), Port: port})
}
