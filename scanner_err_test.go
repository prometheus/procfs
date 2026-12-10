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
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParsersReportReadErrors(t *testing.T) {
	errRead := errors.New("read failed")

	for _, tt := range []struct {
		name  string
		parse func(io.Reader) error
	}{
		{"meminfo", func(r io.Reader) error { _, err := parseMemInfo(r); return err }},
		{"conntrack stat", func(r io.Reader) error { _, err := parseConntrackStat(r); return err }},
		{"net route", func(r io.Reader) error { _, err := parseNetRoute(r); return err }},
		{"psi", func(r io.Reader) error { _, err := parsePSIStats(r); return err }},
		{"fscache", func(r io.Reader) error { _, err := parseFscacheinfo(r); return err }},
		{"ipvs backend", func(r io.Reader) error { _, err := parseIPVSBackendStatus(r); return err }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.parse(iotest.ErrReader(errRead)); !errors.Is(err, errRead) {
				t.Fatalf("expected the read error, got %v", err)
			}
		})
	}
}

func TestProcMapsReportsScannerErrors(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "1"), 0o755); err != nil {
		t.Fatal(err)
	}

	// A valid mapping followed by a line longer than the scanner buffer must
	// not come back as a silently truncated list.
	maps := "00400000-00452000 r-xp 00000000 08:02 173521 /usr/bin/dbus-daemon\n" +
		"00651000-00652000 r--p 00051000 08:02 173521 /" + strings.Repeat("a", bufio.MaxScanTokenSize) + "\n"
	if err := os.WriteFile(filepath.Join(root, "1", "maps"), []byte(maps), 0o644); err != nil {
		t.Fatal(err)
	}

	fs, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := fs.Proc(1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := p.ProcMaps(); !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("expected bufio.ErrTooLong, got %v", err)
	}
}
