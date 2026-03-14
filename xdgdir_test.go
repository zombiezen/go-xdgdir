// Copyright 2026 Roxy Light
//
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
//
// SPDX-License-Identifier: Apache-2.0

package xdgdir

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	tests := []struct {
		env      map[string]string
		wantHome string
		wantDirs []string
	}{
		{
			env:      nil,
			wantDirs: []string{"/etc/xdg"},
		},
		{
			env:      map[string]string{"XDG_CONFIG_HOME": "/foo"},
			wantHome: "/foo",
			wantDirs: []string{"/foo", "/etc/xdg"},
		},
		{
			env:      map[string]string{"HOME": "/foo"},
			wantHome: "/foo/.config",
			wantDirs: []string{"/foo/.config", "/etc/xdg"},
		},
		{
			env:      map[string]string{"XDG_CONFIG_DIRS": "/foo"},
			wantDirs: []string{"/foo"},
		},
		{
			env: map[string]string{
				"XDG_CONFIG_HOME": "/foo",
				"XDG_CONFIG_DIRS": "/bar:/baz",
			},
			wantHome: "/foo",
			wantDirs: []string{"/foo", "/bar", "/baz"},
		},
		{
			env:      map[string]string{"XDG_CONFIG_DIRS": "/foo:/bar"},
			wantDirs: []string{"/foo", "/bar"},
		},
	}

	t.Run("Home", func(t *testing.T) {
		for _, test := range tests {
			dirs := &Dirs{
				Getenv: func(key string) string {
					return test.env[key]
				},
			}
			got, err := dirs.ConfigHome()
			if test.wantHome == "" && err == nil {
				t.Errorf("{%s}.ConfigHome() = %q, <nil>; want _, <error>", formatEnv(test.env), got)
			} else if test.wantHome != "" && (got != test.wantHome || err != nil) {
				t.Errorf("{%s}.ConfigHome() = %q, %v; want %q, <nil>", formatEnv(test.env), got, err, test.wantHome)
			}
		}
	})

	t.Run("Dirs", func(t *testing.T) {
		for _, test := range tests {
			dirs := &Dirs{
				Getenv: func(key string) string {
					return test.env[key]
				},
			}
			got := slices.Collect(dirs.ConfigDirs())
			if !slices.Equal(test.wantDirs, got) {
				t.Errorf("{%s}.ConfigDirs() = %q; want %q", formatEnv(test.env), got, test.wantDirs)
			}
		}
	})

	t.Run("BackwardDirs", func(t *testing.T) {
		for _, test := range tests {
			dirs := &Dirs{
				Getenv: func(key string) string {
					return test.env[key]
				},
			}
			got := slices.Collect(dirs.BackwardConfigDirs())
			want := slices.Clone(test.wantDirs)
			slices.Reverse(want)
			if !slices.Equal(want, got) {
				t.Errorf("{%s}.BackwardConfigDirs() = %q; want %q", formatEnv(test.env), got, want)
			}
		}
	})
}

func TestData(t *testing.T) {
	tests := []struct {
		env      map[string]string
		wantHome string
		wantDirs []string
	}{
		{
			env:      nil,
			wantDirs: []string{"/usr/local/share/", "/usr/share/"},
		},
		{
			env:      map[string]string{"XDG_DATA_HOME": "/foo"},
			wantHome: "/foo",
			wantDirs: []string{"/foo", "/usr/local/share/", "/usr/share/"},
		},
		{
			env:      map[string]string{"HOME": "/foo"},
			wantHome: "/foo/.local/share",
			wantDirs: []string{"/foo/.local/share", "/usr/local/share/", "/usr/share/"},
		},
		{
			env:      map[string]string{"XDG_DATA_DIRS": "/foo"},
			wantDirs: []string{"/foo"},
		},
		{
			env: map[string]string{
				"XDG_DATA_HOME": "/foo",
				"XDG_DATA_DIRS": "/bar:/baz",
			},
			wantHome: "/foo",
			wantDirs: []string{"/foo", "/bar", "/baz"},
		},
		{
			env:      map[string]string{"XDG_DATA_DIRS": "/foo:/bar"},
			wantDirs: []string{"/foo", "/bar"},
		},
	}

	t.Run("Home", func(t *testing.T) {
		for _, test := range tests {
			dirs := &Dirs{
				Getenv: func(key string) string {
					return test.env[key]
				},
			}
			got, err := dirs.DataHome()
			if test.wantHome == "" && err == nil {
				t.Errorf("{%s}.DataHome() = %q, <nil>; want _, <error>", formatEnv(test.env), got)
			} else if test.wantHome != "" && (got != test.wantHome || err != nil) {
				t.Errorf("{%s}.DataHome() = %q, %v; want %q, <nil>", formatEnv(test.env), got, err, test.wantHome)
			}
		}
	})

	t.Run("Dirs", func(t *testing.T) {
		for _, test := range tests {
			dirs := &Dirs{
				Getenv: func(key string) string {
					return test.env[key]
				},
			}
			got := slices.Collect(dirs.DataDirs())
			if !slices.Equal(test.wantDirs, got) {
				t.Errorf("{%s}.DataDirs() = %q; want %q", formatEnv(test.env), got, test.wantDirs)
			}
		}
	})

	t.Run("BackwardDirs", func(t *testing.T) {
		for _, test := range tests {
			dirs := &Dirs{
				Getenv: func(key string) string {
					return test.env[key]
				},
			}
			got := slices.Collect(dirs.BackwardDataDirs())
			want := slices.Clone(test.wantDirs)
			slices.Reverse(want)
			if !slices.Equal(want, got) {
				t.Errorf("{%s}.BackwardDataDirs() = %q; want %q", formatEnv(test.env), got, want)
			}
		}
	})
}

func TestStateHome(t *testing.T) {
	tests := []struct {
		env  map[string]string
		want string
	}{
		{
			env:  nil,
			want: "",
		},
		{
			env:  map[string]string{"XDG_STATE_HOME": "/foo"},
			want: "/foo",
		},
		{
			env:  map[string]string{"HOME": "/foo"},
			want: "/foo/.local/state",
		},
	}

	for _, test := range tests {
		dirs := &Dirs{
			Getenv: func(key string) string {
				return test.env[key]
			},
		}
		got, err := dirs.StateHome()
		if test.want == "" && err == nil {
			t.Errorf("{%s}.StateHome() = %q, <nil>; want _, <error>", formatEnv(test.env), got)
		} else if test.want != "" && (got != test.want || err != nil) {
			t.Errorf("{%s}.StateHome() = %q, %v; want %q, <nil>", formatEnv(test.env), got, err, test.want)
		}
	}
}

func TestCacheHome(t *testing.T) {
	tests := []struct {
		env  map[string]string
		want string
	}{
		{
			env:  nil,
			want: "",
		},
		{
			env:  map[string]string{"XDG_CACHE_HOME": "/foo"},
			want: "/foo",
		},
		{
			env:  map[string]string{"HOME": "/foo"},
			want: "/foo/.cache",
		},
	}

	for _, test := range tests {
		dirs := &Dirs{
			Getenv: func(key string) string {
				return test.env[key]
			},
		}
		got, err := dirs.CacheHome()
		if test.want == "" && err == nil {
			t.Errorf("{%s}.CacheHome() = %q, <nil>; want _, <error>", formatEnv(test.env), got)
		} else if test.want != "" && (got != test.want || err != nil) {
			t.Errorf("{%s}.CacheHome() = %q, %v; want %q, <nil>", formatEnv(test.env), got, err, test.want)
		}
	}
}

func TestRuntimeDir(t *testing.T) {
	tests := []struct {
		env  map[string]string
		want string
	}{
		{
			env:  nil,
			want: "",
		},
		{
			env:  map[string]string{"XDG_RUNTIME_DIR": "/foo"},
			want: "/foo",
		},
		{
			env:  map[string]string{"HOME": "/foo"},
			want: "",
		},
	}

	for _, test := range tests {
		dirs := &Dirs{
			Getenv: func(key string) string {
				return test.env[key]
			},
		}
		got, err := dirs.RuntimeDir()
		if test.want == "" && err == nil {
			t.Errorf("{%s}.RuntimeDir() = %q, <nil>; want _, <error>", formatEnv(test.env), got)
		} else if test.want != "" && (got != test.want || err != nil) {
			t.Errorf("{%s}.RuntimeDir() = %q, %v; want %q, <nil>", formatEnv(test.env), got, err, test.want)
		}
	}
}

func TestValidateRuntimeDir(t *testing.T) {
	if !isSupportedSystem() {
		t.Skipf("Not supported on %s", runtime.GOOS)
	}

	t.Run("NotFound", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "dir")

		if err := validateRuntimeDir(dir); err == nil {
			t.Errorf("validateRuntimeDir(%q) = <nil>; want <error>", dir)
		}
	})

	t.Run("Valid", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "dir")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}

		if err := validateRuntimeDir(dir); err != nil {
			t.Errorf("validateRuntimeDir(%q) = %v; want <nil>", dir, err)
		}
	})

	t.Run("WidePermissions", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "dir")
		if err := os.Mkdir(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		// Do an extra chmod to bypass umask.
		if err := os.Chmod(dir, 0o777); err != nil {
			t.Fatal(err)
		}

		if err := validateRuntimeDir(dir); err == nil {
			t.Errorf("validateRuntimeDir(%q) = <nil>; want <error>", dir)
		}
	})

	t.Run("WrongOwner", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "dir")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chown(dir, os.Geteuid()+1, -1); err != nil {
			t.Skip("Unable to chown:", err)
		}

		if err := validateRuntimeDir(dir); err == nil {
			t.Errorf("validateRuntimeDir(%q) = <nil>; want <error>", dir)
		}
	})
}

func formatEnv(env map[string]string) string {
	sb := new(strings.Builder)
	for _, key := range slices.Sorted(maps.Keys(env)) {
		if sb.Len() > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(key)
		sb.WriteString("=")
		sb.WriteString(env[key])
	}
	return sb.String()
}
