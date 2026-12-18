// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build linux

package sysfs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCXIClass(t *testing.T) {
	fs, err := NewFS(sysTestFixtures)
	if err != nil {
		t.Fatal(err)
	}

	got, err := fs.CXIClass()
	if err != nil {
		t.Fatal(err)
	}

	want := CXIClass{
		{
			Name:            "cxi0",
			Path:            filepath.Join(sysTestFixtures, "class/cxi/cxi0"),
			PCIAddress:      "0000:30:00.0",
			NetDevices:      []string{"hsn0"},
			FirmwareVersion: "1.5.41-ESM-3",
			FRU: CXIFRU{
				Description:  "HPE Slingshot 200Gb NIC",
				PartNumber:   "P43012-001",
				SerialNumber: "SN0123456789",
			},
			Properties: CXIProperties{
				NID:                 new(uint64(0x12a)),
				PIDGranule:          new(uint64(256)),
				CurrentESMLinkSpeed: "Absent",
			},
			Port: CXIPort{
				Link:           "up",
				LinkLayerRetry: "on",
				Loopback:       "off",
				Media:          "electrical",
				Speed:          "200G",
				MTU:            new(uint64(2112)),
			},
			PCIeLinkSpeed: "32.0 GT/s PCIe",
			PCIeLinkWidth: new(uint64(16)),
		},
		{
			// Minimal device: optional attributes are not exposed.
			Name:       "cxi1",
			Path:       filepath.Join(sysTestFixtures, "class/cxi/cxi1"),
			PCIAddress: "0000:30:00.1",
			Properties: CXIProperties{
				NID: new(uint64(0x12b)),
			},
		},
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("unexpected CXIClass (-want +got):\n%s", diff)
	}

	telemetry, err := got[0].Telemetry()
	if err != nil {
		t.Fatal(err)
	}
	wantTelemetry := CXITelemetry{
		"hni_pkts_sent_by_tc_0": {Value: 42, Timestamp: new(1700000000.123456789)},
		"pct_spt_timeouts":      {Value: 7},
	}
	if diff := cmp.Diff(wantTelemetry, telemetry); diff != "" {
		t.Errorf("unexpected cxi0 telemetry (-want +got):\n%s", diff)
	}

	if _, err := got[1].Telemetry(); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected os.ErrNotExist for missing telemetry directory, got %v", err)
	}
}

func TestCXIClassNotPresent(t *testing.T) {
	fs, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fs.CXIClass(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist when cxi class does not exist, got %v", err)
	}
}

func TestParseCXITelemetryCounter(t *testing.T) {
	for _, tt := range []struct {
		raw     string
		want    CXITelemetryCounter
		wantErr bool
	}{
		{raw: "42", want: CXITelemetryCounter{Value: 42}},
		{raw: "42@1700000000.5\n", want: CXITelemetryCounter{Value: 42, Timestamp: new(1700000000.5)}},
		{raw: "18446744073709551615@0", want: CXITelemetryCounter{Value: 18446744073709551615, Timestamp: new(0.0)}},
		{raw: "", wantErr: true},
		{raw: "-1", wantErr: true},
		{raw: "abc", wantErr: true},
		{raw: "42@invalid", wantErr: true},
	} {
		got, err := parseCXITelemetryCounter(tt.raw)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseCXITelemetryCounter(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			continue
		}
		if tt.wantErr {
			continue
		}
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("parseCXITelemetryCounter(%q) mismatch (-want +got):\n%s", tt.raw, diff)
		}
	}
}
