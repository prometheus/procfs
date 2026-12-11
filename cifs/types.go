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

// Package cifs provides parsing of the statistics exposed by the Linux CIFS
// (SMB) client in /proc/fs/cifs/Stats.
package cifs

// Stats contains the statistics of the CIFS client, parsed from
// /proc/fs/cifs/Stats.
//
// The file is only present when the kernel is built with CONFIG_CIFS_STATS.
// The layout is produced by cifs_stats_proc_show in fs/smb/client/cifs_debug.c,
// smb2_print_stats in fs/smb/client/smb2ops.c and cifs_print_stats in
// fs/smb/client/smb1ops.c of the Linux kernel.
type Stats struct {
	// Sessions is the number of allocated CIFS sessions ("CIFS Session").
	Sessions uint64
	// UniqueShares is the number of unique mount targets
	// ("Share (unique mount targets)").
	UniqueShares uint64
	// RequestBuffers is the number of SMB request/response buffers in use.
	RequestBuffers uint64
	// RequestBufferPoolSize is the pool size of the SMB request/response
	// buffers.
	RequestBufferPoolSize uint64
	// SmallRequestBuffers is the number of small SMB request/response
	// buffers in use.
	SmallRequestBuffers uint64
	// SmallRequestBufferPoolSize is the pool size of the small SMB
	// request/response buffers.
	SmallRequestBufferPoolSize uint64
	// Operations is the number of pending operations ("Operations (MIDs)").
	Operations uint64
	// SessionReconnects is the number of session reconnects.
	SessionReconnects uint64
	// ShareReconnects is the number of share reconnects.
	ShareReconnects uint64
	// TotalVFSOperations is the number of VFS operations.
	TotalVFSOperations uint64
	// MaxVFSOperations is the maximum number of VFS operations that were in
	// flight at one time.
	MaxVFSOperations uint64

	// Shares holds the per share statistics, in the order the kernel lists
	// them.
	Shares []ShareStats
}

// ShareStats contains the statistics of a single mounted CIFS share.
//
// Which of the SMB1 and SMB2 fields are populated depends on the protocol
// dialect negotiated for the share. The fields of the other dialect stay zero.
type ShareStats struct {
	// Index is the number the kernel gave the share in the listing.
	Index uint64
	// Name is the tree name of the share, for example \\server\share.
	Name string
	// Disconnected is true when the kernel marked the share as DISCONNECTED.
	Disconnected bool
	// SMBs is the number of SMB requests sent to the share.
	SMBs uint64
	// BytesRead is the number of bytes read from the share. SMB1 prints it
	// on both the "Bytes read" and "Reads" lines with the same counter; if
	// both are present the one that appears later in the file wins.
	BytesRead uint64
	// BytesWritten is the number of bytes written to the share. See BytesRead
	// for how the SMB1 lines interact.
	BytesWritten uint64

	// SMB1 holds the counters printed for shares using SMB1 (CIFS).
	SMB1 SMB1Stats
	// SMB2 holds the counters printed for shares using SMB2 or SMB3.
	SMB2 SMB2Stats
}

// SMB1Stats contains the operation counters of a share using SMB1.
type SMB1Stats struct {
	OplockBreaks uint64
	Reads        uint64
	Writes       uint64
	Flushes      uint64
	Locks        uint64
	HardLinks    uint64
	Symlinks     uint64
	Opens        uint64
	Closes       uint64
	Deletes      uint64
	PosixOpens   uint64
	PosixMkdirs  uint64
	Mkdirs       uint64
	Rmdirs       uint64
	Renames      uint64
	T2Renames    uint64
	FindFirst    uint64
	FindNext     uint64
	FindClose    uint64
}

// SMB2Stats contains the per command counters of a share using SMB2 or SMB3.
//
// Current kernels only print totals for the commands that are tracked per
// share. Older kernels also print Negotiates, SessionSetups, Logoffs, Cancels
// and Echos, which stay zero when they are absent.
type SMB2Stats struct {
	// OpenFilesLocal is the number of open files known locally.
	OpenFilesLocal uint64
	// OpenFilesRemote is the number of files open on the server.
	OpenFilesRemote uint64

	Negotiates       CommandStats
	SessionSetups    CommandStats
	Logoffs          CommandStats
	TreeConnects     CommandStats
	TreeDisconnects  CommandStats
	Creates          CommandStats
	Closes           CommandStats
	Flushes          CommandStats
	Reads            CommandStats
	Writes           CommandStats
	Locks            CommandStats
	IOCTLs           CommandStats
	Cancels          CommandStats
	Echos            CommandStats
	QueryDirectories CommandStats
	ChangeNotifies   CommandStats
	QueryInfos       CommandStats
	SetInfos         CommandStats
	OplockBreaks     CommandStats
}

// CommandStats counts the requests of one SMB2 command and how many of them
// failed.
type CommandStats struct {
	// Sent is the number of requests. The kernel labels it "sent" for some
	// commands and "total" for others, both end up here.
	Sent uint64
	// Failed is the number of requests that failed.
	Failed uint64
}
