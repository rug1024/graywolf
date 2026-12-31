package aprs

import (
	"github.com/chrissnell/graywolf/pkg/ax25"
	"sync"
	"testing"
)

func policyFrame(t *testing.T, source, info string, path []string) *ax25.Frame {
	t.Helper()
	s, err := ax25.ParseAddress(source)
	if err != nil {
		t.Fatal(err)
	}
	d, _ := ax25.ParseAddress("APRS")
	via := []ax25.Address{}
	for _, call := range path {
		a, e := ax25.ParseAddress(call)
		if e != nil {
			t.Fatal(e)
		}
		via = append(via, a)
	}
	f, err := ax25.NewUIFrame(s, d, via, []byte(info))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestReceivePolicySourcesAndScope(t *testing.T) {
	p := &ReceivePolicy{}
	p.Replace(ReceiveFilterConfig{FilterDAPNET: true, IgnoreStations: true, Callsigns: []string{"DL0GY", "N0CALL-7", "TEST-0"}})
	for _, tc := range []struct {
		source, info string
		path         []string
		drop         bool
	}{
		{"DL0GY-13", ">status", nil, true}, {"DL0GY", ">status", nil, true},
		{"N0CALL-7", ">status", nil, true}, {"N0CALL-8", ">status", nil, false},
		{"TEST", ">status", nil, true}, {"TEST-1", ">status", nil, false},
		{"OTHER", ">DL0GY is mentioned", []string{"DL0GY"}, false},
		{"OTHER", "}N0CALL-7>APRS,TCPIP*:>status", nil, true},
		{"OTHER", "}RELAY>APRS:}DL0GY-13>APRS:>status", nil, true},
		{"OTHER", "}N0CALL-8>APRS,DL0GY*:>status", nil, false},
		{"OTHER", ">DAPNET POCSAG", nil, true},
	} {
		if got := p.DropFrame(policyFrame(t, tc.source, tc.info, tc.path)); got != tc.drop {
			t.Errorf("%s %s: drop=%v want %v", tc.source, tc.info, got, tc.drop)
		}
	}
	f := policyFrame(t, "DL0GY", ">DAPNET", nil)
	f.PID = 0xCF
	if p.DropFrame(f) {
		t.Fatal("non-APRS PID affected")
	}
	f.PID = ax25.PIDNoLayer3
	f.Control = 0x00
	if p.DropFrame(f) {
		t.Fatal("connected-mode affected")
	}
	p.Replace(ReceiveFilterConfig{FilterDAPNET: false, IgnoreStations: false, Callsigns: []string{"DL0GY"}})
	if p.DropFrame(policyFrame(t, "DL0GY", ">DAPNET", nil)) {
		t.Fatal("disabled policy still drops")
	}
	var nilPolicy *ReceivePolicy
	if !nilPolicy.DropFrame(policyFrame(t, "OTHER", ">DAPNET", nil)) {
		t.Fatal("legacy DAPNET default lost")
	}
}

func TestReceivePolicyConcurrentSnapshots(t *testing.T) {
	p := &ReceivePolicy{}
	p.Replace(ReceiveFilterConfig{IgnoreStations: true, Callsigns: []string{"TEST"}})
	old := p.Snapshot()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Go(func() {
			for j := 0; j < 100; j++ {
				p.IgnoredCall("TEST-1")
				p.Snapshot().Revision()
			}
		})
	}
	for j := 0; j < 100; j++ {
		p.Replace(ReceiveFilterConfig{})
	}
	wg.Wait()
	if !old.IgnoredCall("TEST-1") || p.IgnoredCall("TEST-1") {
		t.Fatal("snapshot changed with writer")
	}
}
