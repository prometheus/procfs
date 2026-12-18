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
	"regexp"
	"strconv"
	"strings"

	"github.com/prometheus/procfs/internal/parsers"
)

const cxiClassPath = "class/cxi"

var cxiDeviceRE = regexp.MustCompile(`^cxi\d+$`)

// CXIDevice contains info from /sys/class/cxi/<device>/ for an HPE Slingshot
// NIC. Fields are empty or nil if the driver doesn't expose the file.
type CXIDevice struct {
	// Name is the CXI device name, e.g. "cxi0".
	Name string
	// Path is the device's sysfs directory, /sys/class/cxi/<Name>.
	Path string
	// PCIAddress is the PCI address of the NIC, e.g. "0000:30:00.0".
	PCIAddress string
	// NetDevices lists the network interfaces backed by the NIC, e.g. "hsn0".
	NetDevices []string
	// FirmwareVersion is the NIC firmware version from uc/qspi_blob_version.
	FirmwareVersion string
	// FRU contains the field replaceable unit information from fru/.
	FRU CXIFRU
	// Properties contains the device properties from properties/.
	Properties CXIProperties
	// Port contains the Slingshot link information from port/.
	Port CXIPort
	// PCIeLinkSpeed is the current PCIe link speed, e.g. "32.0 GT/s PCIe".
	PCIeLinkSpeed string
	// PCIeLinkWidth is the current number of PCIe lanes.
	PCIeLinkWidth *uint64
}

// CXIFRU contains the field replaceable unit information of a CXI device from
// /sys/class/cxi/<device>/device/fru/.
type CXIFRU struct {
	// Description is the FRU description, e.g. "HPE Slingshot 200Gb NIC".
	Description string
	// PartNumber is the FRU part number.
	PartNumber string
	// SerialNumber is the FRU serial number.
	SerialNumber string
}

// CXIProperties contains the properties of a CXI device from
// /sys/class/cxi/<device>/device/properties/.
type CXIProperties struct {
	// NID is the Slingshot network ID.
	NID *uint64
	// PIDGranule is the number of endpoints per process ID.
	PIDGranule *uint64
	// CurrentESMLinkSpeed is the extended speed mode PCIe link speed, e.g.
	// "32.0 GT/s", "Absent" or "Disabled".
	CurrentESMLinkSpeed string
}

// CXIPort contains the Slingshot link information of a CXI device from
// /sys/class/cxi/<device>/device/port/.
type CXIPort struct {
	// Link is the link state, e.g. "up" or "down".
	Link string
	// LinkLayerRetry is the link layer retry (LLR) state.
	LinkLayerRetry string
	// Loopback is the loopback mode.
	Loopback string
	// Media is the link media type, e.g. "copper" or "optical".
	Media string
	// Speed is the link speed, e.g. "200G".
	Speed string
	// MTU is the link MTU in bytes.
	MTU *uint64
}

// CXITelemetryCounter is a single counter read from
// /sys/class/cxi/<device>/device/telemetry/<name>.
type CXITelemetryCounter struct {
	// Value is the counter value.
	Value uint64
	// Timestamp is the time the counter was sampled, in seconds since the
	// Unix epoch. It is nil when the driver does not report a timestamp.
	Timestamp *float64
}

// CXITelemetry is a collection of CXI telemetry counters, indexed by counter
// name, e.g. "hni_pkts_sent_by_tc_0".
type CXITelemetry map[string]CXITelemetryCounter

// CXIClass is a collection of CXI devices from /sys/class/cxi.
type CXIClass []CXIDevice

// CXIClass returns info for all CXI devices read from /sys/class/cxi.
func (fs FS) CXIClass() (CXIClass, error) {
	path := fs.sys.Path(cxiClassPath)

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var devices CXIClass
	for _, entry := range entries {
		if !cxiDeviceRE.MatchString(entry.Name()) {
			continue
		}
		device, err := fs.parseCXIDevice(entry.Name())
		if err != nil {
			return nil, err
		}
		devices = append(devices, *device)
	}

	return devices, nil
}

func (fs FS) parseCXIDevice(name string) (*CXIDevice, error) {
	path := fs.sys.Path(cxiClassPath, name)
	devicePath := filepath.Join(path, "device")
	device := &CXIDevice{Name: name, Path: path}

	for _, attr := range [...]struct {
		file string
		dest *string
	}{
		{"uc/qspi_blob_version", &device.FirmwareVersion},
		{"fru/description", &device.FRU.Description},
		{"fru/part_number", &device.FRU.PartNumber},
		{"fru/serial_number", &device.FRU.SerialNumber},
		{"properties/current_esm_link_speed", &device.Properties.CurrentESMLinkSpeed},
		{"port/link", &device.Port.Link},
		{"port/link_layer_retry", &device.Port.LinkLayerRetry},
		{"port/loopback", &device.Port.Loopback},
		{"port/media", &device.Port.Media},
		{"port/speed", &device.Port.Speed},
		{"current_link_speed", &device.PCIeLinkSpeed},
	} {
		val, err := readOptionalString(filepath.Join(devicePath, attr.file))
		if err != nil {
			return nil, fmt.Errorf("failed to read %s for %s: %w", attr.file, name, err)
		}
		*attr.dest = val
	}

	for _, attr := range [...]struct {
		file string
		dest **uint64
	}{
		{"properties/nid", &device.Properties.NID},
		{"properties/pid_granule", &device.Properties.PIDGranule},
		{"port/mtu", &device.Port.MTU},
		{"current_link_width", &device.PCIeLinkWidth},
	} {
		val, err := readOptionalCXIUint(filepath.Join(devicePath, attr.file))
		if err != nil {
			return nil, fmt.Errorf("failed to read %s for %s: %w", attr.file, name, err)
		}
		*attr.dest = val
	}

	pciPath, err := filepath.EvalSymlinks(devicePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to resolve PCI device for %s: %w", name, err)
	}
	if err == nil {
		device.PCIAddress = filepath.Base(pciPath)
	}

	netEntries, err := os.ReadDir(filepath.Join(devicePath, "net"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to list network devices for %s: %w", name, err)
	}
	for _, entry := range netEntries {
		device.NetDevices = append(device.NetDevices, entry.Name())
	}

	return device, nil
}

// Telemetry reads the counters in /sys/class/cxi/<device>/device/telemetry/.
// There can be hundreds of them, so they are not read by CXIClass.
// Each file holds the value, optionally followed by "@" and the time the
// counter was sampled, e.g. "42@1700000000.123456789".
func (d CXIDevice) Telemetry() (CXITelemetry, error) {
	dir := filepath.Join(d.Path, "device", "telemetry")

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	telemetry := make(CXITelemetry, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := filepath.Join(dir, entry.Name())
		value, err := parsers.SysReadFile(filename)
		if err != nil {
			if os.IsPermission(err) {
				continue
			}
			return nil, fmt.Errorf("failed to read file %q: %w", filename, err)
		}

		counter, err := parseCXITelemetryCounter(value)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %q: %w", filename, err)
		}
		telemetry[entry.Name()] = counter
	}

	return telemetry, nil
}

func parseCXITelemetryCounter(raw string) (CXITelemetryCounter, error) {
	var counter CXITelemetryCounter

	valueStr, timestampStr, hasTimestamp := strings.Cut(strings.TrimSpace(raw), "@")
	value, err := strconv.ParseUint(valueStr, 10, 64)
	if err != nil {
		return counter, err
	}
	counter.Value = value

	if hasTimestamp {
		timestamp, err := strconv.ParseFloat(timestampStr, 64)
		if err != nil {
			return counter, err
		}
		counter.Timestamp = &timestamp
	}

	return counter, nil
}

func readOptionalString(path string) (string, error) {
	value, err := parsers.SysReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	return value, nil
}

// readOptionalCXIUint is readOptionalUint, but the CXI driver prints some
// properties, like nid, in hex.
func readOptionalCXIUint(path string) (*uint64, error) {
	value, err := parsers.SysReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	v, err := strconv.ParseUint(value, 0, 64)
	if err != nil {
		return nil, err
	}
	return &v, nil
}
