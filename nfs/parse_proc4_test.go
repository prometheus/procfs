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

package nfs_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/prometheus/procfs/nfs"
)

// TestClientV4StatsFollowTheProcedureEnum pins the proc4 counters to the
// NFSPROC4_CLNT_* values the kernel uses as indexes: the line holds
// counts[0..nrprocs-1] in that order, so the Nth count belongs to the
// procedure whose enum value is N.
func TestClientV4StatsFollowTheProcedureEnum(t *testing.T) {
	const nrprocs = 60
	counts := make([]string, 0, nrprocs)
	for i := 0; i < nrprocs; i++ {
		counts = append(counts, fmt.Sprint(i))
	}
	content := "net 0 0 0 0\nrpc 0 0 0\nproc4 " + fmt.Sprint(nrprocs) + " " + strings.Join(counts, " ") + "\n"

	stats, err := nfs.ParseClientRPCStats(strings.NewReader(content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	v4 := stats.ClientV4Stats
	for _, tc := range []struct {
		name string
		got  uint64
		want uint64
	}{
		{"ReclaimComplete", v4.ReclaimComplete, 43},
		{"LayoutGet", v4.LayoutGet, 44},
		{"GetDeviceInfo", v4.GetDeviceInfo, 45},
		{"LayoutCommit", v4.LayoutCommit, 46},
		{"LayoutReturn", v4.LayoutReturn, 47},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %d, want the count at index %d", tc.name, tc.got, tc.want)
		}
	}
}
