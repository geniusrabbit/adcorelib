package adsource

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/geniusrabbit/adcorelib/adquery/bidrequest"
	"github.com/geniusrabbit/adcorelib/adtype"
)

// countingAccessor records whether the wrapper asked for sources.
type countingAccessor struct{ iterated int }

func (a *countingAccessor) Iterator(adtype.BidRequester) adtype.SourceIterator {
	a.iterated++
	return func(func(float32, adtype.Source) bool) {}
}
func (*countingAccessor) SourceByID(context.Context, uint64) (adtype.Source, error) { return nil, nil }
func (*countingAccessor) SetTimeout(context.Context, time.Duration)                  {}

func TestRejectRobots(t *testing.T) {
	robot := &bidrequest.BidRequest{StateFlags: bidrequest.BidRequestFlagBot}
	robot.SetContext(context.Background())
	human := &bidrequest.BidRequest{}
	human.SetContext(context.Background())

	acc := &countingAccessor{}
	wrp, err := NewMultisourceWrapper(WithSourceAccessor(acc), WithRejectRobots(true))
	if err != nil {
		t.Fatal(err)
	}
	if resp := wrp.Bid(robot); !errors.Is(resp.Error(), ErrRobotRejected) {
		t.Fatalf("robot: err=%v, want ErrRobotRejected", resp.Error())
	}
	if acc.iterated != 0 {
		t.Fatal("sources must not be asked for bot traffic")
	}
	_ = wrp.Bid(human)
	if acc.iterated != 1 {
		t.Fatal("human traffic must reach the sources")
	}

	off := &countingAccessor{}
	wrp, _ = NewMultisourceWrapper(WithSourceAccessor(off))
	_ = wrp.Bid(robot)
	if off.iterated != 1 {
		t.Fatal("without the option bots reach the sources")
	}
}
