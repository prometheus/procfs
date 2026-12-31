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

package cifs

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const smb1Share = `1) \\legacy.example.com\share
SMBs: 305 since 2026-12-01 09:30:12 UTC Oplocks breaks: 6
Reads:  44 Bytes: 917504
Writes: 12 Bytes: 262144
Flushes: 3
Locks: 5 HardLinks: 1 Symlinks: 2
Opens: 40 Closes: 38 Deletes: 4
Posix Opens: 7 Posix Mkdirs: 8
Mkdirs: 9 Rmdirs: 10
Renames: 11 T2 Renames 12
FindFirst: 13 FNext 14 FClose 15
`

const smb3Share = `2) \\fileserver.example.com\projects
SMBs: 1240 since 2026-12-01 09:30:12 UTC
Bytes read: 52428800  Bytes written: 1048576
Open files: 7 total (local), 3 open on server
TreeConnects: 1 total 0 failed
TreeDisconnects: 0 total 0 failed
Creates: 211 total 4 failed
Closes: 204 total 0 failed
Flushes: 12 total 0 failed
Reads: 530 total 1 failed
Writes: 96 total 2 failed
Locks: 3 total 0 failed
IOCTLs: 18 total 0 failed
QueryDirectories: 61 total 7 failed
ChangeNotifies: 5 total 0 failed
QueryInfos: 137 total 9 failed
SetInfos: 22 total 0 failed
OplockBreaks: 2 sent 0 failed
`

const globalBlock = `Resources in use
CIFS Session: 3
Share (unique mount targets): 3
SMB Request/Response Buffer: 3 Pool size: 6
SMB Small Req/Resp Buffer: 3 Pool size: 30
Operations (MIDs): 1

2 session 3 share reconnects
Total vfs operations: 1573 maximum at one time: 4
`

func wantGlobal(shares ...ShareStats) *Stats {
	return &Stats{
		Sessions:                   3,
		UniqueShares:               3,
		RequestBuffers:             3,
		RequestBufferPoolSize:      6,
		SmallRequestBuffers:        3,
		SmallRequestBufferPoolSize: 30,
		Operations:                 1,
		SessionReconnects:          2,
		ShareReconnects:            3,
		TotalVFSOperations:         1573,
		MaxVFSOperations:           4,
		Shares:                     shares,
	}
}

var (
	wantSMB1 = ShareStats{
		Index:        1,
		Name:         `\\legacy.example.com\share`,
		SMBs:         305,
		BytesRead:    917504,
		BytesWritten: 262144,
		SMB1: SMB1Stats{
			OplockBreaks: 6,
			Reads:        44,
			Writes:       12,
			Flushes:      3,
			Locks:        5,
			HardLinks:    1,
			Symlinks:     2,
			Opens:        40,
			Closes:       38,
			Deletes:      4,
			PosixOpens:   7,
			PosixMkdirs:  8,
			Mkdirs:       9,
			Rmdirs:       10,
			Renames:      11,
			T2Renames:    12,
			FindFirst:    13,
			FindNext:     14,
			FindClose:    15,
		},
	}

	wantSMB3 = ShareStats{
		Index:        2,
		Name:         `\\fileserver.example.com\projects`,
		SMBs:         1240,
		BytesRead:    52428800,
		BytesWritten: 1048576,
		SMB2: SMB2Stats{
			OpenFilesLocal:   7,
			OpenFilesRemote:  3,
			TreeConnects:     CommandStats{Sent: 1},
			Creates:          CommandStats{Sent: 211, Failed: 4},
			Closes:           CommandStats{Sent: 204},
			Flushes:          CommandStats{Sent: 12},
			Reads:            CommandStats{Sent: 530, Failed: 1},
			Writes:           CommandStats{Sent: 96, Failed: 2},
			Locks:            CommandStats{Sent: 3},
			IOCTLs:           CommandStats{Sent: 18},
			QueryDirectories: CommandStats{Sent: 61, Failed: 7},
			ChangeNotifies:   CommandStats{Sent: 5},
			QueryInfos:       CommandStats{Sent: 137, Failed: 9},
			SetInfos:         CommandStats{Sent: 22},
			OplockBreaks:     CommandStats{Sent: 2},
		},
	}
)

func TestParseStats(t *testing.T) {
	smb1Second := wantSMB1
	smb1Second.Index = 2

	smb3First := wantSMB3
	smb3First.Index = 1

	tests := []struct {
		name  string
		input string
		want  *Stats
	}{
		{
			name:  "empty file",
			input: "",
			want:  &Stats{},
		},
		{
			name:  "global block without shares",
			input: globalBlock,
			want:  wantGlobal(),
		},
		{
			name:  "single SMB1 share",
			input: globalBlock + "\n" + smb1Share,
			want:  wantGlobal(wantSMB1),
		},
		{
			name:  "single SMB2/3 share",
			input: globalBlock + "\n" + strings.Replace(smb3Share, "2)", "1)", 1),
			want:  wantGlobal(smb3First),
		},
		{
			name:  "multiple shares of both dialects",
			input: globalBlock + "\n" + smb1Share + "\n" + smb3Share,
			want:  wantGlobal(wantSMB1, wantSMB3),
		},
		{
			name:  "two SMB1 shares keep their own counters",
			input: globalBlock + "\n" + smb1Share + "\n" + strings.Replace(smb1Share, "1)", "2)", 1),
			want:  wantGlobal(wantSMB1, smb1Second),
		},
		{
			name: "disconnected share",
			input: "1) \\\\server\\data\tDISCONNECTED \n" +
				"SMBs: 4 since 2026-12-01 09:30:12 UTC\n",
			want: &Stats{Shares: []ShareStats{
				{Index: 1, Name: `\\server\data`, Disconnected: true, SMBs: 4},
			}},
		},
		{
			name: "share named like the disconnected marker",
			input: "1) \\\\srv\\DISCONNECTED\n" +
				"SMBs: 2\n",
			want: &Stats{Shares: []ShareStats{
				{Index: 1, Name: `\\srv\DISCONNECTED`, SMBs: 2},
			}},
		},
		{
			name: "share name with spaces",
			input: "1) \\\\server\\team share\n" +
				"SMBs: 1\n",
			want: &Stats{Shares: []ShareStats{
				{Index: 1, Name: `\\server\team share`, SMBs: 1},
			}},
		},
		{
			name: "unknown lines are skipped",
			input: globalBlock +
				"Total Large 10 Small 20 Allocations\n" +
				"Max requests in flight: 5\n" +
				"Total time spent processing by command. Time units are jiffies (250 per second)\n" +
				"  SMB3 CMD\tNumber\tTotal Time\tFastest\tSlowest\n" +
				"  0\t\t1\t2\t\t2\t2\n" +
				"  3 slow responses from fileserver for command 5\n" +
				"\n1) \\\\server\\data\n" +
				"SMBs: 7 since 2026-12-01 09:30:12 UTC\n" +
				"Shiny: 1 new 2 counter\n" +
				"Mystery: 4 total 5 failed\n" +
				"Echos: 9 sent 1 failed\n" +
				"Bytes read: 10  Bytes written: 20\n",
			want: wantGlobal(ShareStats{
				Index:        1,
				Name:         `\\server\data`,
				SMBs:         7,
				BytesRead:    10,
				BytesWritten: 20,
				SMB2:         SMB2Stats{Echos: CommandStats{Sent: 9, Failed: 1}},
			}),
		},
		{
			name: "old kernel with sent labels and per session commands",
			input: "1) \\\\server\\data\n" +
				"SMBs: 20\n" +
				"Negotiates: 1 sent 2 failed\n" +
				"SessionSetups: 3 sent 4 failed\n" +
				"Logoffs: 5 sent 6 failed\n" +
				"Cancels: 7 sent 8 failed\n" +
				"Echos: 9 sent 10 failed\n" +
				"TreeConnects: 11 sent 12 failed\n" +
				"Creates: 0 sent 2 failed\n",
			want: &Stats{Shares: []ShareStats{{
				Index: 1,
				Name:  `\\server\data`,
				SMBs:  20,
				SMB2: SMB2Stats{
					Negotiates:    CommandStats{Sent: 1, Failed: 2},
					SessionSetups: CommandStats{Sent: 3, Failed: 4},
					Logoffs:       CommandStats{Sent: 5, Failed: 6},
					Cancels:       CommandStats{Sent: 7, Failed: 8},
					Echos:         CommandStats{Sent: 9, Failed: 10},
					TreeConnects:  CommandStats{Sent: 11, Failed: 12},
					Creates:       CommandStats{Sent: 0, Failed: 2},
				},
			}}},
		},
		{
			name:  "windows line endings",
			input: "CIFS Session: 2\r\nShare (unique mount targets): 1\r\n",
			want:  &Stats{Sessions: 2, UniqueShares: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseStats(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("unexpected stats (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseStatsMalformed(t *testing.T) {
	tests := []struct {
		name  string
		input string
		line  string
	}{
		{"session count", "CIFS Session: many\n", "line 1"},
		{"negative count", "CIFS Session: -1\n", "line 1"},
		{"buffer pool", "SMB Request/Response Buffer: 3 Pool size: x\n", "line 1"},
		{"reconnects", "Total vfs operations: 90\n", "line 1"},
		{"missing second number", "0 session reconnects share reconnects\n", "line 1"},
		{"smbs counter", "1) \\\\server\\share\nSMBs: lots\n", "line 2"},
		{"oplock breaks", "1) \\\\server\\share\nSMBs: 1 Oplocks breaks: x\n", "line 2"},
		{"smb1 reads", "1) \\\\server\\share\nReads:  4 Bytes: many\n", "line 2"},
		{"smb1 truncated line", "1) \\\\server\\share\nFindFirst: 13 FNext 14\n", "line 2"},
		{"smb2 command", "1) \\\\server\\share\nCreates: x total 0 failed\n", "line 2"},
		{"smb2 failed counter", "1) \\\\server\\share\nCreates: 4 total y failed\n", "line 2"},
		{"smb2 unknown label", "1) \\\\server\\share\nCreates: 4 bogus 0 failed\n", "line 2"},
		{"smb2 bytes", "1) \\\\server\\share\nBytes read: 1  Bytes written: z\n", "line 2"},
		{"smb2 open files", "1) \\\\server\\share\nOpen files: 1 total (local), q open on server\n", "line 2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseStats(strings.NewReader(tt.input))
			if err == nil {
				t.Fatalf("expected an error, got %+v", got)
			}
			if !strings.Contains(err.Error(), tt.line) {
				t.Errorf("error %q does not mention %q", err, tt.line)
			}
		})
	}
}

func TestParseStatsFixture(t *testing.T) {
	f, err := os.Open("testdata/fixtures/proc/fs/cifs/Stats")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	got, err := ParseStats(f)
	if err != nil {
		t.Fatal(err)
	}

	want := &Stats{
		Sessions:                   3,
		UniqueShares:               3,
		RequestBuffers:             3,
		RequestBufferPoolSize:      6,
		SmallRequestBuffers:        3,
		SmallRequestBufferPoolSize: 30,
		Operations:                 1,
		SessionReconnects:          2,
		ShareReconnects:            3,
		TotalVFSOperations:         1573,
		MaxVFSOperations:           4,
	}
	first := wantSMB3
	first.Index = 1
	first.Name = `\\fileserver.example.com\projects`
	second := ShareStats{
		Index:        2,
		Name:         `\\fileserver.example.com\backup`,
		Disconnected: true,
		SMBs:         88,
		BytesWritten: 4096,
		SMB2: SMB2Stats{
			TreeConnects:     CommandStats{Sent: 2, Failed: 1},
			TreeDisconnects:  CommandStats{Sent: 1},
			Creates:          CommandStats{Sent: 6},
			Closes:           CommandStats{Sent: 6},
			Writes:           CommandStats{Sent: 1},
			QueryDirectories: CommandStats{Sent: 2},
			QueryInfos:       CommandStats{Sent: 4},
		},
	}
	third := wantSMB1
	third.Index = 3
	third.Name = `\\legacy.example.com\share`
	want.Shares = []ShareStats{first, second, third}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("unexpected stats (-want +got):\n%s", diff)
	}
}

func TestParseStatsReadError(t *testing.T) {
	_, err := ParseStats(errReader{})
	if !errors.Is(err, errBoom) {
		t.Errorf("expected the reader error, got %v", err)
	}
}

var errBoom = errors.New("boom")

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errBoom }
