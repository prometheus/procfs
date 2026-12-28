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
	"errors"
	"math"
	"os"
	"runtime"
	"strconv"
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

func TestParseProcStatus(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		want  ProcStatus
	}{
		{
			name:  "thread without PID namespaces",
			input: "Name:\tworker\nState:\tS (sleeping)\nTgid:\t12\nPid:\t42\nVmRSS:\t     124 kB\n",
			want:  ProcStatus{PID: 42, Name: "worker", TGID: 12, VmRSS: 124 * 1024},
		},
		{
			name:  "kernel thread with a colon in its name and no memory fields",
			input: "Name:\tkworker/0:1\nTgid:\t42\nPid:\t42\nNSpid:\t42\nThreads:\t1\nvoluntary_ctxt_switches:\t7\n",
			want:  ProcStatus{PID: 42, Name: "kworker/0:1", TGID: 42, NSpids: []uint64{42}, VoluntaryCtxtSwitches: 7},
		},
		{
			name: "IDs across namespaces and CPU ranges",
			input: "Uid:\t1\t2\t3\t4\nGid:\t5\t6\t7\t8\nNSpid:\t42\t1\n" +
				"CapEff:\t000000000000000a\nCpus_allowed_list:\t1-2,5\n",
			want: ProcStatus{
				PID:             42,
				UIDs:            [4]uint64{1, 2, 3, 4},
				GIDs:            [4]uint64{5, 6, 7, 8},
				NSpids:          []uint64{42, 1},
				CapEff:          0xa,
				CpusAllowedList: []uint64{1, 2, 5},
			},
		},
		// Synthetic inputs exercise parser compatibility and numeric boundaries.
		{
			name: "empty",
			want: ProcStatus{PID: 42},
		},
		{
			name:  "extra whitespace and no final newline",
			input: " \tName : worker \t\nPid: 7\nVmRSS: 123 kB",
			want:  ProcStatus{PID: 42, Name: "worker", VmRSS: 123 * 1024},
		},
		{
			name:  "unknown and truncated lines",
			input: "Future: not a number\nVmSize: 8 kB\nVmSize\nName:\nVmRSS:",
			want:  ProcStatus{PID: 42, VmSize: 8 * 1024},
		},
		{
			name:  "ignored decimal errors",
			input: "Tgid: invalid\nVmRSS: 8 kB\nVmRSS: invalid kB\nvoluntary_ctxt_switches: 18446744073709551616\nnonvoluntary_ctxt_switches: 7",
			want:  ProcStatus{PID: 42, VoluntaryCtxtSwitches: math.MaxUint64, NonVoluntaryCtxtSwitches: 7},
		},
		{
			name:  "highest bit of a 64-bit capability mask",
			input: "CapEff:\t8000000000000000\n",
			want:  ProcStatus{PID: 42, CapEff: 1 << 63},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseProcStatus([]byte(tt.input), 42)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("unexpected status (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseProcStatusError(t *testing.T) {
	for _, tt := range []struct {
		field string
		value string
		num   string
		err   error
	}{
		{"Uid", "1\tbad\t3\t4", "bad", strconv.ErrSyntax},
		{"Gid", "1\t2\t3\t18446744073709551616", "18446744073709551616", strconv.ErrRange},
		{"NSpid", "42\tinvalid", "invalid", strconv.ErrSyntax},
		{"CapEff", "xyz", "xyz", strconv.ErrSyntax},
		{"CapBnd", "10000000000000000", "10000000000000000", strconv.ErrRange},
	} {
		t.Run(tt.field, func(t *testing.T) {
			input := "Name:\tworker\nTgid:\t42\n" + tt.field + ":\t" + tt.value + "\n"
			got, err := parseProcStatus([]byte(input), 42)
			var numErr *strconv.NumError
			if !errors.Is(err, tt.err) || !errors.As(err, &numErr) || numErr.Num != tt.num {
				t.Fatalf("got %v, want %v for %q", err, tt.err, tt.num)
			}
			if diff := cmp.Diff(ProcStatus{}, got); diff != "" {
				t.Errorf("expected zero status on error (-want +got):\n%s", diff)
			}
		})
	}
}

func BenchmarkProcStatus(b *testing.B) {
	benchmarkProcStatus(b, procTestFixtures, 26231)
}

func BenchmarkProcStatusSelf(b *testing.B) {
	if runtime.GOOS != "linux" {
		b.Skip("requires a live Linux procfs")
	}
	benchmarkProcStatus(b, DefaultMountPoint, os.Getpid())
}

func benchmarkProcStatus(b *testing.B, mountPoint string, pid int) {
	fs, err := NewFS(mountPoint)
	if err != nil {
		b.Fatal(err)
	}
	p, err := fs.Proc(pid)
	if err != nil {
		b.Fatal(err)
	}

	b.Run("parse", func(b *testing.B) {
		data, err := os.ReadFile(p.path("status"))
		if err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			if _, err := parseProcStatus(data, p.PID); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("full", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := p.NewStatus(); err != nil {
				b.Fatal(err)
			}
		}
	})
}
