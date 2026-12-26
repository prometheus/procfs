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
	"os"
	"path/filepath"
	"testing"
)

func TestFSCIFSStats(t *testing.T) {
	stats, err := getProcFixtures(t).CIFSStats()
	if err != nil {
		t.Fatal(err)
	}

	if want, got := uint64(3), stats.Sessions; want != got {
		t.Errorf("unexpected sessions: want %d, got %d", want, got)
	}
	if want, got := uint64(1573), stats.TotalVFSOperations; want != got {
		t.Errorf("unexpected total vfs operations: want %d, got %d", want, got)
	}
	if want, got := 3, len(stats.Shares); want != got {
		t.Fatalf("unexpected number of shares: want %d, got %d", want, got)
	}
	if want, got := `\\fileserver.example.com\projects`, stats.Shares[0].Name; want != got {
		t.Errorf("unexpected share name: want %q, got %q", want, got)
	}
	if want, got := uint64(211), stats.Shares[0].SMB2.Creates.Sent; want != got {
		t.Errorf("unexpected creates: want %d, got %d", want, got)
	}
	if !stats.Shares[1].Disconnected {
		t.Error("expected the second share to be disconnected")
	}
	if want, got := uint64(15), stats.Shares[2].SMB1.FindClose; want != got {
		t.Errorf("unexpected FClose: want %d, got %d", want, got)
	}
}

func TestFSCIFSStatsMissingFile(t *testing.T) {
	// A kernel without CONFIG_CIFS_STATS has no /proc/fs/cifs/Stats.
	fs, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	_, err = fs.CIFSStats()
	if !os.IsNotExist(err) || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected a not exist error, got %v", err)
	}
}

func TestFSCIFSStatsMalformed(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fs", "cifs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fs", "cifs", "Stats"), []byte("CIFS Session: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fs, err := NewFS(dir)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fs.CIFSStats()
	if !errors.Is(err, ErrFileParse) {
		t.Errorf("expected ErrFileParse, got %v", err)
	}
}
