package driver

import (
	"context"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

func TestNodeGetInfoWithZoneIDUsesMetadataOnly(t *testing.T) {
	t.Setenv("NODE_ID", "vm-1")
	// No connector: any CloudStack API call would panic.
	ns := NewNodeServer(nil, nil, &Options{NodeName: "node-1", NodeZoneID: "zone-1", VolumeAttachLimit: 10})

	resp, err := ns.NodeGetInfo(context.Background(), &csi.NodeGetInfoRequest{})
	if err != nil {
		t.Fatalf("NodeGetInfo: %v", err)
	}
	if resp.GetNodeId() != "vm-1" {
		t.Errorf("node ID = %q, want vm-1", resp.GetNodeId())
	}
	if got := resp.GetAccessibleTopology().GetSegments()[ZoneKey]; got != "zone-1" {
		t.Errorf("zone = %q, want zone-1", got)
	}
}

func TestNodeGetInfoWithZoneIDFailsWithoutMetadata(t *testing.T) {
	t.Setenv("NODE_ID", "")
	ns := NewNodeServer(nil, nil, &Options{NodeName: "node-1", NodeZoneID: "zone-1", VolumeAttachLimit: 10})

	if _, err := ns.NodeGetInfo(context.Background(), &csi.NodeGetInfoRequest{}); err == nil {
		t.Fatal("NodeGetInfo succeeded without a VM ID in metadata")
	}
}

func TestValidateRejectsZoneIDOutsideNodeMode(t *testing.T) {
	for _, mode := range []Mode{ControllerMode, AllMode} {
		o := Options{Mode: mode, NodeZoneID: "zone-1", VolumeAttachLimit: 10}
		if err := o.Validate(); err == nil {
			t.Errorf("mode %s: Validate accepted --node-zone-id", mode)
		}
	}
	o := Options{Mode: NodeMode, NodeZoneID: "zone-1", VolumeAttachLimit: 10}
	if err := o.Validate(); err != nil {
		t.Errorf("node mode: %v", err)
	}
}
