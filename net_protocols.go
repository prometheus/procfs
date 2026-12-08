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
	"strconv"
	"strings"

	"github.com/prometheus/procfs/internal/parsers"
)

// NetProtocolStats stores the contents from /proc/net/protocols.
type NetProtocolStats map[string]NetProtocolStatLine

// NetProtocolStatLine contains a single line parsed from /proc/net/protocols. We
// only care about the first six columns as the rest are not likely to change
// and only serve to provide a set of capabilities for each protocol.
type NetProtocolStatLine struct {
	Name         string // 0 The name of the protocol
	Size         uint64 // 1 The size, in bytes, of a given protocol structure. e.g. sizeof(struct tcp_sock) or sizeof(struct unix_sock)
	Sockets      int64  // 2 Number of sockets in use by this protocol
	Memory       int64  // 3 Number of 4KB pages allocated by all sockets of this protocol
	Pressure     int    // 4 This is either yes, no, or NI (not implemented). For the sake of simplicity we treat NI as not experiencing memory pressure.
	MaxHeader    uint64 // 5 Protocol specific max header size
	Slab         bool   // 6 Indicates whether or not memory is allocated from the SLAB
	ModuleName   string // 7 The name of the module that implemented this protocol or "kernel" if not from a module
	Capabilities NetProtocolCapabilities
}

// NetProtocolCapabilities contains a list of capabilities for each protocol.
// Each field is named after a column of /proc/net/protocols, shown in its
// comment.
type NetProtocolCapabilities struct {
	Close               bool // cl
	Connect             bool // co
	Disconnect          bool // di
	Accept              bool // ac
	IoCtl               bool // io
	Init                bool // in
	Destroy             bool // de
	Shutdown            bool // sh
	SetSockOpt          bool // ss
	GetSockOpt          bool // gs
	SendMsg             bool // se
	RecvMsg             bool // re
	SendPage            bool // sp, removed in Linux 6.5 and always false on later kernels
	Bind                bool // bi
	BacklogRcv          bool // br
	Hash                bool // ha
	UnHash              bool // uh
	GetPort             bool // gp
	EnterMemoryPressure bool // em
}

// NetProtocols reads stats from /proc/net/protocols and returns a map of
// PortocolStatLine entries. As of this writing no official Linux Documentation
// exists, however the source is fairly self-explanatory. The capability
// columns are matched by the names in the header line, since they have
// changed: Linux 6.5 removed the sendpage ("sp") column.
// Linux 2.6.12-rc2 - https://elixir.bootlin.com/linux/v2.6.12-rc2/source/net/core/sock.c#L1452
// Linux 5.10 - https://elixir.bootlin.com/linux/v5.10.4/source/net/core/sock.c#L3586
func (fs FS) NetProtocols() (NetProtocolStats, error) {
	data, err := parsers.ReadFileNoStat(fs.proc.Path("net/protocols"))
	if err != nil {
		return NetProtocolStats{}, err
	}
	return parseNetProtocols(bufio.NewScanner(bytes.NewReader(data)))
}

func parseNetProtocols(s *bufio.Scanner) (NetProtocolStats, error) {
	nps := NetProtocolStats{}

	if !s.Scan() {
		return nps, s.Err()
	}
	header := strings.Fields(s.Text())
	if len(header) < netProtocolFixedColumns {
		return NetProtocolStats{}, fmt.Errorf("%w: Malformed header %q", ErrFileParse, s.Text())
	}
	columns := header[netProtocolFixedColumns:]

	for s.Scan() {
		line, err := nps.parseLine(s.Text(), columns)
		if err != nil {
			return NetProtocolStats{}, err
		}

		nps[line.Name] = *line
	}
	return nps, s.Err()
}

// netProtocolFixedColumns is the number of columns before the capabilities.
const netProtocolFixedColumns = 8

func (ps NetProtocolStats) parseLine(rawLine string, columns []string) (*NetProtocolStatLine, error) {
	line := &NetProtocolStatLine{Capabilities: NetProtocolCapabilities{}}
	var err error
	const enabled = "yes"
	const disabled = "no"

	fields := strings.Fields(rawLine)
	if len(fields) != netProtocolFixedColumns+len(columns) {
		return nil, fmt.Errorf("%w: Malformed line %q", ErrFileParse, rawLine)
	}
	line.Name = fields[0]
	line.Size, err = strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return nil, err
	}
	line.Sockets, err = strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return nil, err
	}
	line.Memory, err = strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return nil, err
	}
	switch fields[4] {
	case enabled:
		line.Pressure = 1
	case disabled:
		line.Pressure = 0
	default:
		line.Pressure = -1
	}
	line.MaxHeader, err = strconv.ParseUint(fields[5], 10, 64)
	if err != nil {
		return nil, err
	}
	switch fields[6] {
	case enabled:
		line.Slab = true
	case disabled:
		line.Slab = false
	default:
		return nil, fmt.Errorf("%w: capability for protocol: %s", ErrFileParse, line.Name)
	}
	line.ModuleName = fields[7]

	err = line.Capabilities.parseCapabilities(columns, fields[netProtocolFixedColumns:])
	if err != nil {
		return nil, err
	}

	return line, nil
}

func (pc *NetProtocolCapabilities) parseCapabilities(columns, capabilities []string) error {
	for i, column := range columns {
		var value bool
		switch capabilities[i] {
		case "y":
			value = true
		case "n":
			value = false
		default:
			return fmt.Errorf("%w: capability block for protocol: position %d", ErrFileParse, i)
		}
		// A column added by a newer kernel has no field and is skipped.
		if field := pc.field(column); field != nil {
			*field = value
		}
	}
	return nil
}

// field returns the field for the given /proc/net/protocols column name, or
// nil if there is none.
func (pc *NetProtocolCapabilities) field(column string) *bool {
	switch column {
	case "cl":
		return &pc.Close
	case "co":
		return &pc.Connect
	case "di":
		return &pc.Disconnect
	case "ac":
		return &pc.Accept
	case "io":
		return &pc.IoCtl
	case "in":
		return &pc.Init
	case "de":
		return &pc.Destroy
	case "sh":
		return &pc.Shutdown
	case "ss":
		return &pc.SetSockOpt
	case "gs":
		return &pc.GetSockOpt
	case "se":
		return &pc.SendMsg
	case "re":
		return &pc.RecvMsg
	case "sp":
		return &pc.SendPage
	case "bi":
		return &pc.Bind
	case "br":
		return &pc.BacklogRcv
	case "ha":
		return &pc.Hash
	case "uh":
		return &pc.UnHash
	case "gp":
		return &pc.GetPort
	case "em":
		return &pc.EnterMemoryPressure
	}
	return nil
}
