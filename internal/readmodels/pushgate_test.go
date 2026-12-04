package readmodels

import (
	"context"
	"errors"
	"testing"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/push"
)

type fakePushDeviceGate struct {
	rows []PushDeviceView
	err  error

	removed []string
}

func (f *fakePushDeviceGate) Upsert(context.Context, domain.Extension, string, push.Transport, string) error {
	return nil
}

func (f *fakePushDeviceGate) List(context.Context, domain.Extension) ([]PushDeviceView, error) {
	return f.rows, f.err
}

func (f *fakePushDeviceGate) Remove(_ context.Context, _ domain.Extension, deviceID string) error {
	f.removed = append(f.removed, deviceID)
	return nil
}

// TestPushDeviceRegistrySkipsUnparsableTransports pins the adapter's
// one rule: a device row whose transport is outside the vocabulary is
// skipped at fan time (never a lookup miss), and a failing list stays
// an error.
func TestPushDeviceRegistrySkipsUnparsableTransports(t *testing.T) {
	owner := domain.MustParseExtension("1001")
	gate := &fakePushDeviceGate{rows: []PushDeviceView{
		{DeviceID: "a", Transport: push.TransportNtfy, Token: "t-a"},
		{DeviceID: "b", Transport: push.Transport("hand-seeded"), Token: "t-b"},
	}}
	devices, err := PushDeviceRegistry(gate).List(context.Background(), owner)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(devices) != 1 || devices[0] != (push.Device{DeviceID: "a", Transport: push.TransportNtfy, Token: "t-a"}) {
		t.Fatalf("devices = %+v, want only the ntfy row", devices)
	}
	if err := PushDeviceRegistry(gate).Remove(context.Background(), owner, "a"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if len(gate.removed) != 1 || gate.removed[0] != "a" {
		t.Fatalf("Remove must reach the gate, got %v", gate.removed)
	}
	want := errors.New("store down")
	if _, err := PushDeviceRegistry(&fakePushDeviceGate{err: want}).List(context.Background(), owner); !errors.Is(err, want) {
		t.Fatalf("a failing list must surface its error, got %v", err)
	}
}
