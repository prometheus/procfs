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
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/prometheus/procfs/internal/parsers"
)

// SystemCPUCpuidleStateStats contains the statistics of a single idle state of
// a single CPU, from `/sys/devices/system/cpu/cpu[0-9]*/cpuidle/state[0-9]*/`.
//
// Which attributes exist depends on the kernel version and the cpuidle driver.
// Attributes that are not present are left nil (or empty for strings).
//
// See https://docs.kernel.org/admin-guide/pm/cpuidle.html and
// https://www.kernel.org/doc/Documentation/ABI/testing/sysfs-devices-system-cpu
type SystemCPUCpuidleStateStats struct {
	// CPU is the CPU number, e.g. "0" for `cpu0`.
	CPU string
	// State is the index of the idle state, e.g. "2" for `state2`.
	State string

	// Name is the short, symbolic name of the state (e.g. "C1E").
	Name string
	// Desc is a free-form description of the state.
	Desc string

	// TimeMicroseconds is the total time spent in the state, in microseconds.
	TimeMicroseconds *uint64
	// Usage is the number of times the state was entered.
	Usage *uint64
	// Above is the number of times the state was entered but the CPU was idle
	// for less than the target residency, i.e. a shallower state would have
	// been a better choice.
	Above *uint64
	// Below is the number of times the state was entered but the CPU was idle
	// for long enough that a deeper state would have been a better choice.
	Below *uint64
	// Rejected is the number of times entering the state was requested by the
	// governor but rejected by the driver.
	Rejected *uint64
	// LatencyMicroseconds is the exit latency of the state, in microseconds.
	LatencyMicroseconds *uint64
	// ResidencyMicroseconds is the target residency of the state, in microseconds.
	ResidencyMicroseconds *uint64
	// PowerMilliwatts is the power drawn in the state, in milliwatts. Most
	// drivers report 0 here because the value is not known.
	PowerMilliwatts *uint64
	// Disabled reports whether the state is disabled for this CPU.
	Disabled *bool
}

// SystemCpuidle returns the idle state statistics for all idle states of all
// CPUs that expose a `cpuidle` directory.
//
// If no CPU has a `cpuidle` directory (for example because there is no cpuidle
// driver), the returned error wraps os.ErrNotExist.
func (fs FS) SystemCpuidle() ([]SystemCPUCpuidleStateStats, error) {
	cpus, err := filepath.Glob(fs.sys.Path("devices/system/cpu/cpu[0-9]*"))
	if err != nil {
		return nil, err
	}

	var stats []SystemCPUCpuidleStateStats
	found := false
	for _, cpu := range cpus {
		states, err := filepath.Glob(filepath.Join(cpu, "cpuidle", "state[0-9]*"))
		if err != nil {
			return nil, err
		}
		if len(states) > 0 {
			found = true
		}

		cpuName := strings.TrimPrefix(filepath.Base(cpu), "cpu")
		for _, state := range states {
			s, err := parseCpuidleState(state)
			if err != nil {
				return nil, err
			}
			s.CPU = cpuName
			s.State = strings.TrimPrefix(filepath.Base(state), "state")
			stats = append(stats, *s)
		}
	}

	if !found {
		return nil, fmt.Errorf("could not find any cpuidle files: %w", os.ErrNotExist)
	}

	return stats, nil
}

func parseCpuidleState(path string) (*SystemCPUCpuidleStateStats, error) {
	s := &SystemCPUCpuidleStateStats{}

	var err error
	if s.Name, err = readOptionalSysString(filepath.Join(path, "name")); err != nil {
		return nil, err
	}
	if s.Desc, err = readOptionalSysString(filepath.Join(path, "desc")); err != nil {
		return nil, err
	}

	uints := []struct {
		file string
		dst  **uint64
	}{
		{"time", &s.TimeMicroseconds},
		{"usage", &s.Usage},
		{"above", &s.Above},
		{"below", &s.Below},
		{"rejected", &s.Rejected},
		{"latency", &s.LatencyMicroseconds},
		{"residency", &s.ResidencyMicroseconds},
		{"power", &s.PowerMilliwatts},
	}
	for _, u := range uints {
		if *u.dst, err = readOptionalSysUint(filepath.Join(path, u.file)); err != nil {
			return nil, err
		}
	}

	disable, err := readOptionalSysUint(filepath.Join(path, "disable"))
	if err != nil {
		return nil, err
	}
	if disable != nil {
		b := *disable != 0
		s.Disabled = &b
	}

	return s, nil
}

// readOptionalSysString reads a sysfs attribute, returning an empty string if
// the attribute does not exist or cannot be read.
func readOptionalSysString(path string) (string, error) {
	v, err := parsers.SysReadFile(path)
	if err != nil {
		if isOptionalSysfsError(err) {
			return "", nil
		}
		return "", err
	}
	return v, nil
}

// readOptionalSysUint reads an unsigned integer sysfs attribute, returning nil
// if the attribute does not exist or cannot be read.
func readOptionalSysUint(path string) (*uint64, error) {
	v, err := parsers.SysReadUintFromFile(path)
	if err != nil {
		if isOptionalSysfsError(err) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func isOptionalSysfsError(err error) bool {
	return os.IsNotExist(err) || os.IsPermission(err) || errors.Is(err, syscall.EAGAIN)
}
