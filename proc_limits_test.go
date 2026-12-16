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
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func TestLimits(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	l, err := p.Limits()
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		want uint64
		have uint64
	}{
		{name: "cpu time", want: 18446744073709551615, have: l.CPUTime},
		{name: "file size", want: 18446744073709551615, have: l.FileSize},
		{name: "data size", want: 18446744073709551615, have: l.DataSize},
		{name: "stack size", want: 8388608, have: l.StackSize},
		{name: "core file size", want: 0, have: l.CoreFileSize},
		{name: "resident set", want: 18446744073709551615, have: l.ResidentSet},
		{name: "processes", want: 62898, have: l.Processes},
		{name: "open files", want: 2048, have: l.OpenFiles},
		{name: "locked memory", want: 18446744073708503040, have: l.LockedMemory},
		{name: "address space", want: 8589934592, have: l.AddressSpace},
		{name: "file locks", want: 18446744073709551615, have: l.FileLocks},
		{name: "pending signals", want: 62898, have: l.PendingSignals},
		{name: "msgqueue size", want: 819200, have: l.MsqqueueSize},
		{name: "nice priority", want: 0, have: l.NicePriority},
		{name: "realtime priority", want: 0, have: l.RealtimePriority},
		{name: "realtime timeout", want: 18446744073709551615, have: l.RealtimeTimeout},
	} {
		if test.want != test.have {
			t.Errorf("want %s %d, have %d", test.name, test.want, test.have)
		}
	}
}

func TestParseProcLimits(t *testing.T) {
	for _, tt := range []struct {
		name string
		rows string
		want ProcLimits
		err  error
	}{
		{"header only", "", ProcLimits{}, nil},
		{"no units or final newline", "Max nice priority  10 20", ProcLimits{NicePriority: 10}, nil},
		{"single spaces", "Max open files 123 456 files\n", ProcLimits{OpenFiles: 123}, nil},
		{"only values padded", "Max processes 12                   20                   processes\n", ProcLimits{Processes: 12}, nil},
		{"unpadded unlimited", "Max core file size unlimited unlimited bytes\n", ProcLimits{CoreFileSize: math.MaxUint64}, nil},
		{"25-byte name", "Max future resource limit 123 456   \nMax processes  12 20\n", ProcLimits{Processes: 12}, nil},
		{"longer name with known prefix", "Max open files per process unlimited unlimited files\nMax processes  12 20\n", ProcLimits{Processes: 12}, nil},
		{"number in name", "Max 32 bit address space size 123 456 bytes\n", ProcLimits{}, nil},
		{"unlimited", "Max processes  unlimited unlimited processes\n", ProcLimits{Processes: math.MaxUint64}, nil},
		{"max uint64", "Max file size  18446744073709551615 unlimited bytes\n", ProcLimits{FileSize: math.MaxUint64}, nil},
		{"unknown limit", "Max future limit  10 unlimited\nMax processes  12 20\n", ProcLimits{Processes: 12}, nil},
		{"invalid prefix", "invalid Max open files  12 20\n", ProcLimits{}, ErrFileParse},
		{"missing values", "Max core file size\n", ProcLimits{}, ErrFileParse},
		{"missing hard limit", "Max processes  12 20\nMax open files  42\n", ProcLimits{}, ErrFileParse},
		{"units instead of hard limit", "Max open files  42 files\n", ProcLimits{}, ErrFileParse},
		{"invalid hard limit", "Max open files 42 100x files\n", ProcLimits{}, strconv.ErrSyntax},
		{"hard limit overflow", "Max open files 42 18446744073709551616 files\n", ProcLimits{}, strconv.ErrRange},
		{"hard limit overflow without units", "Max nice priority 10 18446744073709551616\n", ProcLimits{}, strconv.ErrRange},
		{"invalid number", "Max open files  invalid 42\n", ProcLimits{}, strconv.ErrSyntax},
		{"overflow", "Max open files  18446744073709551616 unlimited\n", ProcLimits{}, strconv.ErrRange},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseProcLimits(strings.NewReader("header\n"+tt.rows), "limits")
			if got != tt.want || !errors.Is(err, tt.err) || (err != nil && !errors.Is(err, ErrFileParse)) {
				t.Fatalf("got %+v, %v; want %+v, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestParseProcLimitsReadError(t *testing.T) {
	r := io.MultiReader(strings.NewReader("header\nMax processes  12 20\n"), iotest.ErrReader(io.ErrUnexpectedEOF))
	got, err := parseProcLimits(r, "limits")
	if got != (ProcLimits{Processes: 12}) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected partial limits and a read error, got %+v, %v", got, err)
	}
}

func BenchmarkParseProcLimits(b *testing.B) {
	const path = procTestFixtures + "/26231/limits"
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	var r bytes.Reader
	b.ReportAllocs()
	for b.Loop() {
		r.Reset(data)
		if _, err := parseProcLimits(&r, path); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkProcLimits(b *testing.B) {
	fs, err := NewFS(procTestFixtures)
	if err != nil {
		b.Fatal(err)
	}
	p, err := fs.Proc(26231)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := p.Limits(); err != nil {
			b.Fatal(err)
		}
	}
}
