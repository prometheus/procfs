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
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSystemCpuidle(t *testing.T) {
	fs, err := NewFS(sysTestFixtures)
	if err != nil {
		t.Fatal(err)
	}

	got, err := fs.SystemCpuidle()
	if err != nil {
		t.Fatal(err)
	}

	u := func(v uint64) *uint64 { return &v }
	b := func(v bool) *bool { return &v }

	want := []SystemCPUCpuidleStateStats{
		{
			CPU: "0", State: "0", Name: "POLL", Desc: "CPUIDLE CORE POLL IDLE",
			TimeMicroseconds: u(1024), Usage: u(9), Above: u(0), Below: u(3), Rejected: u(0),
			LatencyMicroseconds: u(0), ResidencyMicroseconds: u(0), PowerMilliwatts: u(4294967295),
			Disabled: b(false),
		},
		{
			CPU: "0", State: "1", Name: "C1", Desc: "MWAIT 0x00",
			TimeMicroseconds: u(75432198), Usage: u(1500123), Above: u(412), Below: u(77001), Rejected: u(2),
			LatencyMicroseconds: u(1), ResidencyMicroseconds: u(2), PowerMilliwatts: u(0),
			Disabled: b(false),
		},
		{
			CPU: "0", State: "2", Name: "C1E", Desc: "MWAIT 0x01",
			TimeMicroseconds: u(912345678), Usage: u(2300456), Above: u(88123), Below: u(150444), Rejected: u(0),
			LatencyMicroseconds: u(10), ResidencyMicroseconds: u(20), PowerMilliwatts: u(0),
			Disabled: b(true),
		},
		{
			CPU: "0", State: "3", Name: "C6", Desc: "MWAIT 0x20",
			TimeMicroseconds: u(18446744073709), Usage: u(51200069), Above: u(24243157), Below: u(0), Rejected: u(0),
			LatencyMicroseconds: u(133), ResidencyMicroseconds: u(600), PowerMilliwatts: u(0),
			Disabled: b(false),
		},
		// cpu1 comes from a kernel without above/below/rejected.
		{
			CPU: "1", State: "0", Name: "POLL", Desc: "CPUIDLE CORE POLL IDLE",
			TimeMicroseconds: u(2048), Usage: u(17),
			LatencyMicroseconds: u(0), ResidencyMicroseconds: u(0), PowerMilliwatts: u(0),
			Disabled: b(false),
		},
		{
			CPU: "1", State: "1", Name: "C2", Desc: "ACPI FFH MWAIT 0x10",
			TimeMicroseconds: u(5000000), Usage: u(60000),
			LatencyMicroseconds: u(18), ResidencyMicroseconds: u(36), PowerMilliwatts: u(0),
			Disabled: b(false),
		},
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("unexpected cpuidle stats (-want +got):\n%s", diff)
	}
}

func TestSystemCpuidleNotExist(t *testing.T) {
	// The proc fixtures contain no devices/system/cpu directory at all.
	fs, err := NewFS("../testdata/fixtures/proc")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fs.SystemCpuidle()
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected an error wrapping os.ErrNotExist, got %v", err)
	}
}
