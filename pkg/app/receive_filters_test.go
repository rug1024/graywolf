package app

import (
	"context"
	"github.com/chrissnell/graywolf/pkg/app/ingress"
	"github.com/chrissnell/graywolf/pkg/aprs"
	"github.com/chrissnell/graywolf/pkg/configstore"
	pb "github.com/chrissnell/graywolf/pkg/ipcproto"
	"github.com/chrissnell/graywolf/pkg/packetlog"
	"testing"
	"time"
)

func TestIgnoredRFAndKISSBeforeConsumers(t *testing.T) {
	s, err := configstore.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.UpsertReceiveFilters(context.Background(), aprs.ReceiveFilterConfig{FilterDAPNET: true, IgnoreStations: true, Callsigns: []string{"TEST"}}); err != nil {
		t.Fatal(err)
	}
	// Unwired consumers panic if reached: the guard must stop even before
	// KISS/AGW broadcast, not merely before the map or messages router.
	a := &App{store: s, plog: packetlog.New(packetlog.Config{})}
	for _, source := range []ingress.Source{ingress.Modem(), ingress.KissTnc(9)} {
		for _, info := range []string{">ignored", "}TEST-7>APRS:>inner"} {
			call := "TEST-1"
			if info[0] == '}' {
				call = "OTHER"
			}
			f := buildUIFrame(t, call, info, nil)
			raw, _ := f.Encode()
			a.dispatchRxFrame(context.Background(), rxFanoutItem{rf: &pb.ReceivedFrame{Channel: 4, Data: raw}, src: source}, nil)
		}
	}
	if a.plog.Len() != 0 {
		t.Fatal("ignored frame recorded")
	}
}

func TestDAPNETObservationLocalOnly(t *testing.T) {
	h := newKissTncHarness(t)
	defer h.stop()
	s, err := configstore.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h.app.store = s
	if err = s.UpsertReceiveFilters(context.Background(), aprs.ReceiveFilterConfig{FilterDAPNET: false}); err != nil {
		t.Fatal(err)
	}
	f := buildUIFrame(t, "OTHER", "!5131.04N/00713.58E#DAPNET transmitter", []string{"WIDE2-1"})
	raw, _ := f.Encode()
	h.app.rxFanout <- rxFanoutItem{rf: &pb.ReceivedFrame{Channel: 1, Data: raw}, src: ingress.KissTnc(9)}
	h.waitDispatched(1, time.Second)
	if h.app.plog.Len() != 1 {
		t.Fatal("observation missing from packet log")
	}
	if len(h.aprsOut) != 0 {
		t.Fatal("observation reached ACK/iGate APRS fanout")
	}
	if h.sink.Len() != 0 {
		t.Fatal("observation was digipeated")
	}
}
