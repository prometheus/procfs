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
	"errors"
	"strings"
	"testing"
)

func TestFscacheinfoMalformedFields(t *testing.T) {
	for _, line := range []string{
		"Cookies: idx=1 dat=2",
		"Objects: alc nal=1 avl=1 ded=1",
	} {
		t.Run(line, func(t *testing.T) {
			_, err := parseFscacheinfo(strings.NewReader(line))
			if !errors.Is(err, ErrFileParse) {
				t.Fatalf("expected ErrFileParse, got %v", err)
			}
			if strings.Contains(err.Error(), "%!w") {
				t.Errorf("badly formatted error: %v", err)
			}
		})
	}
}
