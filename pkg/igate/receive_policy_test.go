package igate

import (
	"context"
	"github.com/chrissnell/graywolf/pkg/aprs"
	"github.com/chrissnell/graywolf/pkg/ax25"
	"github.com/chrissnell/graywolf/pkg/txgovernor"
	"testing"
)

func TestISReceivePolicyBeforeHookAndDownlink(t *testing.T) {
	hooks, sends := 0, 0
	p := &aprs.ReceivePolicy{}
	p.Replace(aprs.ReceiveFilterConfig{FilterDAPNET: false, IgnoreStations: true, Callsigns: []string{"W5ABC-7"}})
	ig := newTestIgate(t, &stubGovernor{fn: func(context.Context, uint32, *ax25.Frame, txgovernor.SubmitSource) error { sends++; return nil }})
	ig.cfg.ReceivePolicy = p
	ig.cfg.IsRxHook = func(*aprs.DecodedAPRSPacket, string) { hooks++ }
	ig.handleISLine(gateableLine)
	ig.handleISLine("OTHER>APRS:}W5ABC-7>APRS:>ignored inner")
	if hooks != 0 || sends != 0 {
		t.Fatal("ignored IS reached hook/downlink")
	}
	p.Replace(aprs.ReceiveFilterConfig{FilterDAPNET: false})
	ig.handleISLine("W5ABC-7>APRS::KE7XYZ   :DAPNET observation{1")
	if hooks != 1 || sends != 0 {
		t.Fatalf("observation hooks=%d sends=%d", hooks, sends)
	}
	ig.handleISLine(gateableLine)
	if hooks != 2 || sends != 1 {
		t.Fatalf("ordinary packet hooks=%d sends=%d", hooks, sends)
	}
}
