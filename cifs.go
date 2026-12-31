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
	"fmt"

	"github.com/prometheus/procfs/cifs"
	"github.com/prometheus/procfs/internal/parsers"
)

// CIFSStats returns the statistics of the CIFS (SMB) client.
// The file only exists when the kernel is built with CONFIG_CIFS_STATS, so
// callers can check the returned error with errors.Is(err, os.ErrNotExist).
// See https://www.kernel.org/doc/html/latest/admin-guide/cifs/usage.html
func (fs FS) CIFSStats() (*cifs.Stats, error) {
	path := fs.proc.Path("fs/cifs/Stats")
	b, err := parsers.ReadFileNoStat(path)
	if err != nil {
		return nil, err
	}

	stats, err := cifs.ParseStats(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%w: cannot parse %s: %w", ErrFileParse, path, err)
	}

	return stats, nil
}
