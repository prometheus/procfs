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
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ParseStats parses the contents of /proc/fs/cifs/Stats.
//
// Lines the parser does not know are skipped, so counters added by newer
// kernels do not break it. A known line with a malformed number is an error.
// The layout follows cifs_stats_proc_show in the kernel's fs/smb/client/cifs_debug.c.
func ParseStats(r io.Reader) (*Stats, error) {
	var (
		stats Stats
		share *ShareStats
	)

	s := bufio.NewScanner(r)
	for n := 1; s.Scan(); n++ {
		line := strings.TrimRight(s.Text(), " \t\r")
		if line == "" {
			continue
		}

		if index, name, ok := parseShareHeader(line); ok {
			sh := ShareStats{Index: index}
			sh.Name, sh.Disconnected = splitDisconnected(name)
			stats.Shares = append(stats.Shares, sh)
			share = &stats.Shares[len(stats.Shares)-1]
			continue
		}

		var err error
		if share == nil {
			err = stats.parseLine(line)
		} else {
			err = share.parseLine(line)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}

	return &stats, nil
}

// parseShareHeader recognizes the "N) \\server\share" line that starts the
// section of a share.
func parseShareHeader(line string) (uint64, string, bool) {
	num, name, ok := strings.Cut(line, ") ")
	if !ok {
		return 0, "", false
	}
	index, err := strconv.ParseUint(num, 10, 64)
	if err != nil {
		return 0, "", false
	}
	return index, strings.TrimSpace(name), true
}

// splitDisconnected removes the tab separated DISCONNECTED marker from the
// tree name.
func splitDisconnected(name string) (string, bool) {
	// The kernel prints a tab before the marker, so a share that is itself
	// called "DISCONNECTED" keeps its name.
	trimmed, ok := strings.CutSuffix(name, "\tDISCONNECTED")
	if !ok {
		return name, false
	}
	return strings.TrimSpace(trimmed), true
}

// scan parses line according to format, which holds one %d verb per target.
func scan(line, format string, targets ...any) error {
	if _, err := fmt.Sscanf(line, format, targets...); err != nil {
		return fmt.Errorf("%w: cannot parse %q", err, line)
	}
	return nil
}

// parseLine handles the lines before the first share header.
func (s *Stats) parseLine(line string) error {
	switch {
	case strings.HasPrefix(line, "CIFS Session:"):
		return scan(line, "CIFS Session: %d", &s.Sessions)
	case strings.HasPrefix(line, "Share (unique mount targets):"):
		return scan(line, "Share (unique mount targets): %d", &s.UniqueShares)
	case strings.HasPrefix(line, "SMB Request/Response Buffer:"):
		return scan(line, "SMB Request/Response Buffer: %d Pool size: %d",
			&s.RequestBuffers, &s.RequestBufferPoolSize)
	case strings.HasPrefix(line, "SMB Small Req/Resp Buffer:"):
		return scan(line, "SMB Small Req/Resp Buffer: %d Pool size: %d",
			&s.SmallRequestBuffers, &s.SmallRequestBufferPoolSize)
	case strings.HasPrefix(line, "Operations (MIDs):"):
		return scan(line, "Operations (MIDs): %d", &s.Operations)
	case strings.HasSuffix(line, "share reconnects"):
		return scan(line, "%d session %d share reconnects",
			&s.SessionReconnects, &s.ShareReconnects)
	case strings.HasPrefix(line, "Total vfs operations:"):
		return scan(line, "Total vfs operations: %d maximum at one time: %d",
			&s.TotalVFSOperations, &s.MaxVFSOperations)
	}
	return nil
}

// parseLine handles the lines of a share section.
func (sh *ShareStats) parseLine(line string) error {
	// Every SMB2 command line ends in "N sent M failed" or "N total M
	// failed". SMB1 uses the same labels for lines without a failed counter,
	// so this check has to come first.
	if strings.HasSuffix(line, " failed") {
		return sh.SMB2.parseCommand(line)
	}

	s1 := &sh.SMB1
	switch {
	case strings.HasPrefix(line, "SMBs:"):
		if err := scan(line, "SMBs: %d", &sh.SMBs); err != nil {
			return err
		}
		// SMB1 prints the oplock breaks on the same line. The kernel spells
		// it "Oplocks breaks", so the typo is intentional.
		if _, rest, ok := strings.Cut(line, "Oplocks breaks:"); ok {
			return scan(rest, "%d", &s1.OplockBreaks)
		}
	case strings.HasPrefix(line, "Bytes read:"):
		return scan(line, "Bytes read: %d Bytes written: %d", &sh.BytesRead, &sh.BytesWritten)
	case strings.HasPrefix(line, "Open files:"):
		return scan(line, "Open files: %d total (local), %d open on server",
			&sh.SMB2.OpenFilesLocal, &sh.SMB2.OpenFilesRemote)
	case strings.HasPrefix(line, "Reads:"):
		return scan(line, "Reads: %d Bytes: %d", &s1.Reads, &sh.BytesRead)
	case strings.HasPrefix(line, "Writes:"):
		return scan(line, "Writes: %d Bytes: %d", &s1.Writes, &sh.BytesWritten)
	case strings.HasPrefix(line, "Flushes:"):
		return scan(line, "Flushes: %d", &s1.Flushes)
	case strings.HasPrefix(line, "Locks:"):
		return scan(line, "Locks: %d HardLinks: %d Symlinks: %d",
			&s1.Locks, &s1.HardLinks, &s1.Symlinks)
	case strings.HasPrefix(line, "Opens:"):
		return scan(line, "Opens: %d Closes: %d Deletes: %d",
			&s1.Opens, &s1.Closes, &s1.Deletes)
	case strings.HasPrefix(line, "Posix Opens:"):
		return scan(line, "Posix Opens: %d Posix Mkdirs: %d",
			&s1.PosixOpens, &s1.PosixMkdirs)
	case strings.HasPrefix(line, "Mkdirs:"):
		return scan(line, "Mkdirs: %d Rmdirs: %d", &s1.Mkdirs, &s1.Rmdirs)
	case strings.HasPrefix(line, "Renames:"):
		return scan(line, "Renames: %d T2 Renames %d", &s1.Renames, &s1.T2Renames)
	case strings.HasPrefix(line, "FindFirst:"):
		return scan(line, "FindFirst: %d FNext %d FClose %d",
			&s1.FindFirst, &s1.FindNext, &s1.FindClose)
	}
	return nil
}

// parseCommand parses a "Creates: 5 total 0 failed" style line. Commands this
// package does not know are skipped.
func (s *SMB2Stats) parseCommand(line string) error {
	label, rest, ok := strings.Cut(line, ": ")
	if !ok {
		return nil
	}

	var cmd *CommandStats
	switch label {
	case "Negotiates":
		cmd = &s.Negotiates
	case "SessionSetups":
		cmd = &s.SessionSetups
	case "Logoffs":
		cmd = &s.Logoffs
	case "TreeConnects":
		cmd = &s.TreeConnects
	case "TreeDisconnects":
		cmd = &s.TreeDisconnects
	case "Creates":
		cmd = &s.Creates
	case "Closes":
		cmd = &s.Closes
	case "Flushes":
		cmd = &s.Flushes
	case "Reads":
		cmd = &s.Reads
	case "Writes":
		cmd = &s.Writes
	case "Locks":
		cmd = &s.Locks
	case "IOCTLs":
		cmd = &s.IOCTLs
	case "Cancels":
		cmd = &s.Cancels
	case "Echos":
		cmd = &s.Echos
	case "QueryDirectories":
		cmd = &s.QueryDirectories
	case "ChangeNotifies":
		cmd = &s.ChangeNotifies
	case "QueryInfos":
		cmd = &s.QueryInfos
	case "SetInfos":
		cmd = &s.SetInfos
	case "OplockBreaks":
		cmd = &s.OplockBreaks
	default:
		return nil
	}

	var kind string
	if err := scan(rest, "%d %s %d failed", &cmd.Sent, &kind, &cmd.Failed); err != nil {
		return fmt.Errorf("%w: %q", err, line)
	}
	// Kernels print "total" for most commands and "sent" for the others.
	if kind != "total" && kind != "sent" {
		return fmt.Errorf("unexpected label %q in %q", kind, line)
	}
	return nil
}
