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

package procfs

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestProcStatus(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		want int
		have int
	}{
		{name: "Pid", want: 26231, have: s.PID},
		{name: "Tgid", want: 26231, have: s.TGID},
		{name: "NSpid", want: 1, have: int(s.NSpids[0])},
		{name: "VmPeak", want: 58472 * 1024, have: int(s.VmPeak)},
		{name: "VmSize", want: 58440 * 1024, have: int(s.VmSize)},
		{name: "VmLck", want: 0 * 1024, have: int(s.VmLck)},
		{name: "VmPin", want: 0 * 1024, have: int(s.VmPin)},
		{name: "VmHWM", want: 8028 * 1024, have: int(s.VmHWM)},
		{name: "VmRSS", want: 6716 * 1024, have: int(s.VmRSS)},
		{name: "RssAnon", want: 2092 * 1024, have: int(s.RssAnon)},
		{name: "RssFile", want: 4624 * 1024, have: int(s.RssFile)},
		{name: "RssShmem", want: 0 * 1024, have: int(s.RssShmem)},
		{name: "VmData", want: 2580 * 1024, have: int(s.VmData)},
		{name: "VmStk", want: 136 * 1024, have: int(s.VmStk)},
		{name: "VmExe", want: 948 * 1024, have: int(s.VmExe)},
		{name: "VmLib", want: 6816 * 1024, have: int(s.VmLib)},
		{name: "VmPTE", want: 128 * 1024, have: int(s.VmPTE)},
		{name: "VmPMD", want: 12 * 1024, have: int(s.VmPMD)},
		{name: "VmSwap", want: 660 * 1024, have: int(s.VmSwap)},
		{name: "HugetlbPages", want: 0 * 1024, have: int(s.HugetlbPages)},
		{name: "VoluntaryCtxtSwitches", want: 4742839, have: int(s.VoluntaryCtxtSwitches)},
		{name: "NonVoluntaryCtxtSwitches", want: 1727500, have: int(s.NonVoluntaryCtxtSwitches)},
		{name: "TotalCtxtSwitches", want: 4742839 + 1727500, have: int(s.TotalCtxtSwitches())},
	} {
		if test.want != test.have {
			t.Errorf("want %s %d, have %d", test.name, test.want, test.have)
		}
	}
}

func TestProcStatusName(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}
	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}
	if want, have := "prometheus", s.Name; want != have {
		t.Errorf("want name %s, have %s", want, have)
	}
}

func TestProcStatusNameTrim(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26235)
	if err != nil {
		t.Fatal(err)
	}
	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}
	if want, have := "kube-proxy", s.Name; want != have {
		t.Errorf("want name %s, have %s", want, have)
	}
}

func TestProcStatusUIDs(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}

	if want, have := [4]uint64{1000, 1000, 1000, 0}, s.UIDs; want != have {
		t.Errorf("want uids %v, have %v", want, have)
	}
}

func TestProcStatusGIDs(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}

	if want, have := [4]uint64{1001, 1001, 1001, 0}, s.GIDs; want != have {
		t.Errorf("want gids %v, have %v", want, have)
	}
}

func TestCpusAllowedList(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}

	want := []uint64{0, 1, 2, 3, 4, 5, 6, 7}

	if diff := cmp.Diff(want, s.CpusAllowedList); diff != "" {
		t.Fatalf("unexpected CpusAllowedList (-want +got):\n%s", diff)
	}
}

func TestCalcCpusAllowedList(t *testing.T) {
	for _, test := range []struct {
		input string
		want  []uint64
	}{
		{"7", []uint64{7}},
		{"2-4,7,10-11", []uint64{2, 3, 4, 7, 10, 11}},
		{"0,4,8,12", []uint64{0, 4, 8, 12}},
		// Preserve the existing behavior for non-kernel input.
		{"5-6, 3-5, 3", []uint64{3, 3, 4, 5, 5, 6}},
		{"4-4", []uint64{4}},
		{"4-2", nil},
		{"1-3-5", []uint64{1, 2, 3}},
		{"", []uint64{0}},
		// Both an exact MaxUint64 and an overflowing end would wrap the loop.
		{"1,2-18446744073709551615,3", []uint64{1, 3}},
		{"1,2-18446744073709551616,3", []uint64{1, 3}},
	} {
		if diff := cmp.Diff(test.want, calcCpusAllowedList(test.input)); diff != "" {
			t.Errorf("calcCpusAllowedList(%q) mismatch (-want +got):\n%s", test.input, diff)
		}
	}
}

func TestCalcCpusAllowedListLargeRange(t *testing.T) {
	// A range larger than the allocation hint must still be expanded in full.
	cpus := calcCpusAllowedList("0-8192")
	if len(cpus) != 8193 {
		t.Fatalf("got %d CPUs, want 8193", len(cpus))
	}
	for i, cpu := range cpus {
		if cpu != uint64(i) {
			t.Fatalf("CPU at index %d: got %d, want %d", i, cpu, i)
		}
	}
}

func BenchmarkCalcCpusAllowedList(b *testing.B) {
	for _, input := range []string{
		"7", "0-7", "0-63", "0-159", "0-255", "0-511", "0-1023",
		"0-31,64-95", "0,4,8,12,16,20,24,28",
	} {
		b.Run(input, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				calcCpusAllowedList(input)
			}
		})
	}
}

func TestNsPids(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26235)
	if err != nil {
		t.Fatal(err)
	}

	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}

	want := []uint64{26235, 1}

	if diff := cmp.Diff(want, s.NSpids); diff != "" {
		t.Fatalf("unexpected NsPids (-want +got):\n%s", diff)
	}
}

func TestCaps(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	s, err := p.NewStatus()
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		want uint64
		have uint64
	}{
		{name: "CapInh", want: 0x0000000000000000, have: s.CapInh},
		{name: "CapPrm", want: 0x0000003fffffffff, have: s.CapPrm},
		{name: "CapEff", want: 0x0000003fffffffff, have: s.CapEff},
		{name: "CapBnd", want: 0x0000003fffffffff, have: s.CapBnd},
		{name: "CapAmb", want: 0x0000000000000000, have: s.CapAmb},
	} {
		if test.want != test.have {
			t.Errorf("want %s %d, have %d", test.name, test.want, test.have)
		}
	}
}
