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
	"os"
	"path/filepath"
	"testing"
)

func TestNamespace(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	namespace, err := p.Namespace("mnt")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Namespace{"mnt", 4026531840}); namespace != want {
		t.Errorf("want %v, have %v", want, namespace)
	}

	if _, err := p.Namespace("missing"); err == nil {
		t.Fatal("want missing namespace error")
	}
}

func TestNamespaceRejectsInvalidNames(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"", ".", "..", "../mnt", "ns/mnt", `ns\\mnt`} {
		t.Run(name, func(t *testing.T) {
			if _, err := p.Namespace(name); err == nil {
				t.Errorf("want invalid namespace name error for %q", name)
			}
		})
	}
}

func TestNamespaceIgnoresOtherInvalidEntries(t *testing.T) {
	root := t.TempDir()
	nsDir := filepath.Join(root, "1", "ns")
	if err := os.MkdirAll(nsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("mnt:[42]", filepath.Join(nsDir, "mnt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("invalid", filepath.Join(nsDir, "other")); err != nil {
		t.Fatal(err)
	}

	fs, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := fs.Proc(1)
	if err != nil {
		t.Fatal(err)
	}

	namespace, err := p.Namespace("mnt")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Namespace{"mnt", 42}); namespace != want {
		t.Errorf("want %v, have %v", want, namespace)
	}
	if _, err := p.Namespaces(); err == nil {
		t.Fatal("want Namespaces to fail on the invalid unrelated entry")
	}
}

func TestNewNamespaces(t *testing.T) {
	p, err := getProcFixtures(t).Proc(26231)
	if err != nil {
		t.Fatal(err)
	}

	namespaces, err := p.Namespaces()
	if err != nil {
		t.Fatal(err)
	}

	expectedNamespaces := map[string]Namespace{
		"mnt": {"mnt", 4026531840},
		"net": {"net", 4026531993},
	}

	if want, have := len(expectedNamespaces), len(namespaces); want != have {
		t.Errorf("want %d parsed namespaces, have %d", want, have)
	}
	for _, ns := range namespaces {
		if want, have := expectedNamespaces[ns.Type], ns; want != have {
			t.Errorf("%s: want %v, have %v", ns.Type, want, have)
		}
	}
}
