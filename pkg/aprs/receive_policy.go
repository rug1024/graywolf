package aprs

import (
	"strings"
	"sync/atomic"

	"github.com/chrissnell/graywolf/pkg/ax25"
)

// ReceiveFilterConfig is independent of message, digipeater and uplink lists.
type ReceiveFilterConfig struct {
	FilterDAPNET   bool     `json:"filter_dapnet"`
	IgnoreStations bool     `json:"ignore_stations"`
	Callsigns      []string `json:"callsigns"`
}

type receiveSnapshot struct {
	ReceiveFilterConfig
	ignored  map[string]struct{}
	revision uint64
}

// ReceivePolicy publishes immutable snapshots; packet reception never queries
// SQLite and changing these preferences does not restart radio/KISS services.
// Its zero value (or nil receiver) preserves the previous DAPNET-on default.
type ReceivePolicy struct {
	current atomic.Pointer[receiveSnapshot]
}

func (p *ReceivePolicy) Replace(c ReceiveFilterConfig) {
	s := &receiveSnapshot{ReceiveFilterConfig: c, ignored: make(map[string]struct{})}
	s.Callsigns = append([]string{}, c.Callsigns...)
	for _, call := range c.Callsigns {
		s.ignored[strings.ToUpper(strings.TrimSpace(call))] = struct{}{}
	}
	if old := p.current.Load(); old != nil {
		s.revision = old.revision + 1
	} else {
		s.revision = 1
	}
	p.current.Store(s)
}

func (p *ReceivePolicy) Snapshot() *ReceivePolicy {
	s := &ReceivePolicy{}
	if p != nil {
		s.current.Store(p.current.Load())
	}
	return s
}

func (p *ReceivePolicy) Revision() uint64 {
	if p != nil {
		if s := p.current.Load(); s != nil {
			return s.revision
		}
	}
	return 0
}

func (p *ReceivePolicy) FilterDAPNET() bool {
	if p != nil {
		if s := p.current.Load(); s != nil {
			return s.FilterDAPNET
		}
	}
	return true
}

func (p *ReceivePolicy) IgnoredCall(call string) bool {
	if p == nil {
		return false
	}
	s := p.current.Load()
	if s == nil || !s.IgnoreStations {
		return false
	}
	full := strings.ToUpper(strings.TrimSpace(call))
	if _, ok := s.ignored[full]; ok {
		return true
	}
	base, _, hasSSID := strings.Cut(full, "-")
	if _, ok := s.ignored[base]; ok {
		return true
	}
	if !hasSSID {
		_, ok := s.ignored[full+"-0"]
		return ok
	}
	return false
}

// Only UI/PID-F0 APRS is affected. Check the original sender in each
// third-party header, never digipeaters or calls mentioned in payload text.
func (p *ReceivePolicy) DropFrame(f *ax25.Frame) bool {
	if f == nil || !f.IsUI() || f.PID != ax25.PIDNoLayer3 {
		return false
	}
	if p.FilterDAPNET() && IsDAPNETFrame(f) {
		return true
	}
	if p == nil {
		return false
	}
	s := p.current.Load()
	if s == nil || !s.IgnoreStations || len(s.ignored) == 0 {
		return false
	}
	if p.IgnoredCall(f.Source.String()) {
		return true
	}
	info := string(f.Info)
	for depth := 0; depth < 16 && strings.HasPrefix(info, "}"); depth++ {
		header, payload, ok := strings.Cut(info[1:], ":")
		if !ok {
			break
		}
		source, _, ok := strings.Cut(header, ">")
		if !ok {
			break
		}
		if p.IgnoredCall(source) {
			return true
		}
		info = payload
	}
	return false
}

func (p *ReceivePolicy) IgnoredPacket(pkt *DecodedAPRSPacket) bool {
	for depth := 0; depth < 16 && pkt != nil; depth++ {
		if p.IgnoredCall(pkt.Source) {
			return true
		}
		pkt = pkt.ThirdParty
	}
	return false
}
