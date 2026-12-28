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
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/prometheus/procfs/internal/parsers"
)

// ProcStatus provides status information about the process,
// read from /proc/[pid]/status.
type ProcStatus struct {
	// The process ID.
	PID int
	// The process name.
	Name string

	// Thread group ID.
	TGID int
	// List of Pid namespace.
	NSpids []uint64

	// Peak virtual memory size.
	VmPeak uint64 // nolint:revive
	// Virtual memory size.
	VmSize uint64 // nolint:revive
	// Locked memory size.
	VmLck uint64 // nolint:revive
	// Pinned memory size.
	VmPin uint64 // nolint:revive
	// Peak resident set size.
	VmHWM uint64 // nolint:revive
	// Resident set size (sum of RssAnnon RssFile and RssShmem).
	VmRSS uint64 // nolint:revive
	// Size of resident anonymous memory.
	RssAnon uint64 // nolint:revive
	// Size of resident file mappings.
	RssFile uint64 // nolint:revive
	// Size of resident shared memory.
	RssShmem uint64 // nolint:revive
	// Size of data segments.
	VmData uint64 // nolint:revive
	// Size of stack segments.
	VmStk uint64 // nolint:revive
	// Size of text segments.
	VmExe uint64 // nolint:revive
	// Shared library code size.
	VmLib uint64 // nolint:revive
	// Page table entries size.
	VmPTE uint64 // nolint:revive
	// Size of second-level page tables.
	VmPMD uint64 // nolint:revive
	// Swapped-out virtual memory size by anonymous private.
	VmSwap uint64 // nolint:revive
	// Size of hugetlb memory portions
	HugetlbPages uint64

	// Number of voluntary context switches.
	VoluntaryCtxtSwitches uint64
	// Number of involuntary context switches.
	NonVoluntaryCtxtSwitches uint64

	// UIDs of the process (Real, effective, saved set, and filesystem UIDs)
	UIDs [4]uint64
	// GIDs of the process (Real, effective, saved set, and filesystem GIDs)
	GIDs [4]uint64

	// CpusAllowedList: List of cpu cores processes are allowed to run on.
	CpusAllowedList []uint64

	// CapInh is the bitmap of inheritable capabilities
	//
	// See: https://www.kernel.org/doc/man-pages/online/pages/man7/capabilities.7.html
	CapInh uint64
	// CapPrm is the bitmap of permitted capabilities
	CapPrm uint64
	// CapEff is the bitmap of effective capabilities
	CapEff uint64
	// CapBnd is the bitmap of bounding capabilities
	CapBnd uint64
	// CapAmb is the bitmap of ambient capabilities
	CapAmb uint64
}

// NewStatus returns the process status from /proc/[pid]/status.
//
// See: https://docs.kernel.org/filesystems/proc.html#process-specific-subdirectories
func (p Proc) NewStatus() (ProcStatus, error) {
	data, err := parsers.ReadFileNoStat(p.path("status"))
	if err != nil {
		return ProcStatus{}, err
	}

	return parseProcStatus(data, p.PID)
}

func parseProcStatus(data []byte, pid int) (ProcStatus, error) {
	s := ProcStatus{PID: pid}

	for line := range bytes.SplitSeq(data, []byte("\n")) {
		k, v, ok := bytes.Cut(line, []byte(":"))
		if !ok {
			continue
		}

		k = bytes.TrimSpace(k)
		v = bytes.TrimSpace(v)
		v = bytes.TrimSuffix(v, []byte(" kB"))

		if err := s.fillStatus(k, v); err != nil {
			return ProcStatus{}, err
		}
	}

	return s, nil
}

// Scalar decimal fields historically use the value returned even on parse errors.
func parseStatusUint(v []byte) uint64 {
	n, _ := strconv.ParseUint(string(v), 10, 64)
	return n
}

func parseStatusBytes(v []byte) uint64 {
	return parseStatusUint(v) * 1024
}

func parseStatusIDs(v []byte, ids *[4]uint64) error {
	i := 0
	for id := range bytes.SplitSeq(v, []byte("\t")) {
		var err error
		ids[i], err = strconv.ParseUint(string(id), 10, bits.UintSize)
		if err != nil {
			return err
		}
		i++
	}
	return nil
}

func (s *ProcStatus) fillStatus(k, v []byte) error {
	switch string(k) {
	case "Tgid":
		s.TGID = int(parseStatusUint(v))
	case "Name":
		s.Name = string(v)
	case "Uid":
		return parseStatusIDs(v, &s.UIDs)
	case "Gid":
		return parseStatusIDs(v, &s.GIDs)
	case "NSpid":
		nspids, err := calcNSPidsList(v)
		if err != nil {
			return err
		}
		s.NSpids = nspids
	case "VmPeak":
		s.VmPeak = parseStatusBytes(v)
	case "VmSize":
		s.VmSize = parseStatusBytes(v)
	case "VmLck":
		s.VmLck = parseStatusBytes(v)
	case "VmPin":
		s.VmPin = parseStatusBytes(v)
	case "VmHWM":
		s.VmHWM = parseStatusBytes(v)
	case "VmRSS":
		s.VmRSS = parseStatusBytes(v)
	case "RssAnon":
		s.RssAnon = parseStatusBytes(v)
	case "RssFile":
		s.RssFile = parseStatusBytes(v)
	case "RssShmem":
		s.RssShmem = parseStatusBytes(v)
	case "VmData":
		s.VmData = parseStatusBytes(v)
	case "VmStk":
		s.VmStk = parseStatusBytes(v)
	case "VmExe":
		s.VmExe = parseStatusBytes(v)
	case "VmLib":
		s.VmLib = parseStatusBytes(v)
	case "VmPTE":
		s.VmPTE = parseStatusBytes(v)
	case "VmPMD":
		s.VmPMD = parseStatusBytes(v)
	case "VmSwap":
		s.VmSwap = parseStatusBytes(v)
	case "HugetlbPages":
		s.HugetlbPages = parseStatusBytes(v)
	case "voluntary_ctxt_switches":
		s.VoluntaryCtxtSwitches = parseStatusUint(v)
	case "nonvoluntary_ctxt_switches":
		s.NonVoluntaryCtxtSwitches = parseStatusUint(v)
	case "Cpus_allowed_list":
		s.CpusAllowedList = calcCpusAllowedList(string(v))
	case "CapInh":
		var err error
		s.CapInh, err = strconv.ParseUint(string(v), 16, 64)
		if err != nil {
			return err
		}
	case "CapPrm":
		var err error
		s.CapPrm, err = strconv.ParseUint(string(v), 16, 64)
		if err != nil {
			return err
		}
	case "CapEff":
		var err error
		s.CapEff, err = strconv.ParseUint(string(v), 16, 64)
		if err != nil {
			return err
		}
	case "CapBnd":
		var err error
		s.CapBnd, err = strconv.ParseUint(string(v), 16, 64)
		if err != nil {
			return err
		}
	case "CapAmb":
		var err error
		s.CapAmb, err = strconv.ParseUint(string(v), 16, 64)
		if err != nil {
			return err
		}
	}

	return nil
}

// TotalCtxtSwitches returns the total context switch.
func (s ProcStatus) TotalCtxtSwitches() uint64 {
	return s.VoluntaryCtxtSwitches + s.NonVoluntaryCtxtSwitches
}

func calcCpusAllowedList(cpuString string) []uint64 {
	s := strings.Split(cpuString, ",")

	var g []uint64

	for _, cpu := range s {
		// parse cpu ranges, example: 1-3=[1,2,3]
		if l := strings.Split(strings.TrimSpace(cpu), "-"); len(l) > 1 {
			startCPU, _ := strconv.ParseUint(l[0], 10, 64)
			endCPU, _ := strconv.ParseUint(l[1], 10, 64)

			for i := startCPU; i <= endCPU; i++ {
				g = append(g, i)
			}
		} else if len(l) == 1 {
			cpu, _ := strconv.ParseUint(l[0], 10, 64)
			g = append(g, cpu)
		}
	}

	slices.Sort(g)
	return g
}

func calcNSPidsList(v []byte) ([]uint64, error) {
	var nspids []uint64

	for id := range bytes.SplitSeq(v, []byte("\t")) {
		nspid, err := strconv.ParseUint(string(id), 10, 64)
		if err != nil {
			return nil, err
		}
		nspids = append(nspids, nspid)
	}

	return nspids, nil
}
