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
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ProcLimits represents the soft limits for each of the process's resource
// limits. For more information see getrlimit(2):
// http://man7.org/linux/man-pages/man2/getrlimit.2.html.
type ProcLimits struct {
	// CPU time limit in seconds.
	CPUTime uint64
	// Maximum size of files that the process may create.
	FileSize uint64
	// Maximum size of the process's data segment (initialized data,
	// uninitialized data, and heap).
	DataSize uint64
	// Maximum size of the process stack in bytes.
	StackSize uint64
	// Maximum size of a core file.
	CoreFileSize uint64
	// Limit of the process's resident set in pages.
	ResidentSet uint64
	// Maximum number of processes that can be created for the real user ID of
	// the calling process.
	Processes uint64
	// Value one greater than the maximum file descriptor number that can be
	// opened by this process.
	OpenFiles uint64
	// Maximum number of bytes of memory that may be locked into RAM.
	LockedMemory uint64
	// Maximum size of the process's virtual memory address space in bytes.
	AddressSpace uint64
	// Limit on the combined number of flock(2) locks and fcntl(2) leases that
	// this process may establish.
	FileLocks uint64
	// Limit of signals that may be queued for the real user ID of the calling
	// process.
	PendingSignals uint64
	// Limit on the number of bytes that can be allocated for POSIX message
	// queues for the real user ID of the calling process.
	MsqqueueSize uint64
	// Limit of the nice priority set using setpriority(2) or nice(2).
	NicePriority uint64
	// Limit of the real-time priority set using sched_setscheduler(2) or
	// sched_setparam(2).
	RealtimePriority uint64
	// Limit (in microseconds) on the amount of CPU time that a process
	// scheduled under a real-time scheduling policy may consume without making
	// a blocking system call.
	RealtimeTimeout uint64
}

const (
	limitsFields    = 4
	limitsUnlimited = "unlimited"
)

var limitsMatch = regexp.MustCompile(`(Max \w+\s??\w*\s?\w*)\s{2,}(\w+)\s+(\w+)`)

// NewLimits returns the current soft limits of the process.
//
// Deprecated: Use p.Limits() instead.
func (p Proc) NewLimits() (ProcLimits, error) {
	return p.Limits()
}

// Limits returns the current soft limits of the process.
func (p Proc) Limits() (ProcLimits, error) {
	f, err := os.Open(p.path("limits"))
	if err != nil {
		return ProcLimits{}, err
	}
	defer f.Close()

	return parseProcLimits(f, f.Name())
}

func parseProcLimits(r io.Reader, path string) (ProcLimits, error) {
	var l ProcLimits
	s := bufio.NewScanner(r)

	s.Scan() // Skip limits header

	for s.Scan() {
		if l.parseLimitRow(s.Bytes()) {
			continue
		}

		// Preserve the matching and error behavior for nonstandard rows.
		fields := limitsMatch.FindStringSubmatch(s.Text())
		if len(fields) != limitsFields {
			return ProcLimits{}, fmt.Errorf("%w: couldn't parse %q line %q", ErrFileParse, path, s.Text())
		}
		if dst := l.field(strings.TrimSpace(fields[1])); dst != nil {
			value, err := parseLimitValue(fields[2])
			if err != nil {
				return ProcLimits{}, fmt.Errorf("%w: couldn't parse value %q: %w", ErrFileParse, fields[2], err)
			}
			*dst = value
		}
	}

	return l, s.Err()
}

// Linux pads the limit name and both values with spaces. Only the soft
// limit is returned, but the hard limit must still be present.
func (l *ProcLimits) parseLimitRow(line []byte) bool {
	name, values, ok := bytes.Cut(line, []byte("  "))
	if !ok {
		return false
	}
	dst := l.field(string(name))
	if dst == nil {
		return false
	}
	soft, hard, _ := bytes.Cut(bytes.TrimLeft(values, " "), []byte(" "))
	hard = bytes.TrimLeft(hard, " ")
	if !bytes.HasPrefix(hard, []byte(limitsUnlimited)) && (len(hard) == 0 || hard[0] < '0' || hard[0] > '9') {
		return false
	}
	value, err := parseLimitValue(string(soft))
	if err != nil {
		return false
	}
	*dst = value
	return true
}

func (l *ProcLimits) field(name string) *uint64 {
	switch name {
	case "Max cpu time":
		return &l.CPUTime
	case "Max file size":
		return &l.FileSize
	case "Max data size":
		return &l.DataSize
	case "Max stack size":
		return &l.StackSize
	case "Max core file size":
		return &l.CoreFileSize
	case "Max resident set":
		return &l.ResidentSet
	case "Max processes":
		return &l.Processes
	case "Max open files":
		return &l.OpenFiles
	case "Max locked memory":
		return &l.LockedMemory
	case "Max address space":
		return &l.AddressSpace
	case "Max file locks":
		return &l.FileLocks
	case "Max pending signals":
		return &l.PendingSignals
	case "Max msgqueue size":
		return &l.MsqqueueSize
	case "Max nice priority":
		return &l.NicePriority
	case "Max realtime priority":
		return &l.RealtimePriority
	case "Max realtime timeout":
		return &l.RealtimeTimeout
	}
	return nil
}

func parseLimitValue(s string) (uint64, error) {
	if s == limitsUnlimited {
		return math.MaxUint64, nil
	}
	return strconv.ParseUint(s, 10, 64)
}
