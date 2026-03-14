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

// Package xdgdir provides functions for looking up the base directories
// specified in the [XDG Base Directory Specification].
//
// [XDG Base Directory Specification]: https://specifications.freedesktop.org/basedir/0.8/
package xdgdir

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"os"
	"path"
	"runtime"
	"strings"
)

// ConfigHome returns the path to the base directory
// relative to which user-specific configuration files should be written on the running system.
func ConfigHome() (string, error) {
	if !isSupportedSystem() {
		return "", errUnsupported
	}
	return (*Dirs)(nil).ConfigHome()
}

// ConfigDirs returns an iterator over the preference-ordered base directories
// to search for configuration files on the running system.
func ConfigDirs() (iter.Seq[string], error) {
	if !isSupportedSystem() {
		return nil, errUnsupported
	}
	return (*Dirs)(nil).ConfigDirs(), nil
}

// BackwardConfigDirs returns an iterator over the reverse-preference-ordered base directories
// to search for configuration files on the running system.
func BackwardConfigDirs() (iter.Seq[string], error) {
	if !isSupportedSystem() {
		return nil, errUnsupported
	}
	return (*Dirs)(nil).BackwardConfigDirs(), nil
}

// DataHome returns the path to the base directory
// relative to which user-specific data files should be written on the running system.
func DataHome() (string, error) {
	if !isSupportedSystem() {
		return "", errUnsupported
	}
	return (*Dirs)(nil).DataHome()
}

// DataDirs returns an iterator over the preference-ordered base directories
// to search for data files on the running system.
func DataDirs() (iter.Seq[string], error) {
	if !isSupportedSystem() {
		return nil, errUnsupported
	}
	return (*Dirs)(nil).DataDirs(), nil
}

// BackwardDataDirs returns an iterator over the reverse-preference-ordered base directories
// to search for data files on the running system.
func BackwardDataDirs() (iter.Seq[string], error) {
	if !isSupportedSystem() {
		return nil, errUnsupported
	}
	return (*Dirs)(nil).BackwardDataDirs(), nil
}

// StateHome returns the path to the base directory
// relative to which user-specific state data should be written on the running system.
func StateHome() (string, error) {
	if !isSupportedSystem() {
		return "", errUnsupported
	}
	return (*Dirs)(nil).StateHome()
}

// CacheHome returns the path to the base directory
// relative to which non-essential (cached) data should be written on the running system.
func CacheHome() (string, error) {
	if !isSupportedSystem() {
		return "", errUnsupported
	}
	return (*Dirs)(nil).CacheHome()
}

// RuntimeDir returns the path to the base directory
// relative to which user-specific non-essential runtime files
// and other file objects (such as sockets, named pipes, etc.)
// should be stored.
// RuntimeDir will return an error if the directory does not exist
// or the permissions are incorrect.
func RuntimeDir() (string, error) {
	if !isSupportedSystem() {
		return "", errUnsupported
	}
	dir, err := (*Dirs)(nil).RuntimeDir()
	if err != nil {
		return "", err
	}
	if err := validateRuntimeDir(dir); err != nil {
		return dir, err
	}
	return dir, nil
}

func validateRuntimeDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("$XDG_RUNTIME_DIR: %w", err)
	}
	if got, want := info.Mode(), os.ModeDir|0o700; got.Perm() != want.Perm() || got.Type() != want.Type() {
		return fmt.Errorf("$XDG_RUNTIME_DIR: %s: incorrect mode %v", path, got)
	}
	if got, want := fileOwner(info), os.Geteuid(); want == -1 || got != want {
		return fmt.Errorf("$XDG_RUNTIME_DIR: %s: owner (uid=%d) is not current user (uid=%d)", path, got, want)
	}
	return nil
}

func isSupportedSystem() bool {
	return os.PathSeparator == '/' && os.PathListSeparator == ':'
}

var errUnsupported = errors.New("XDG base directories not supported on " + runtime.GOOS)

// Dirs represents a set of environment variables for computing base directories.
// Using the methods on this struct can be useful for computing the base directories
// in testing or remote scenarios.
type Dirs struct {
	// Getenv is the function to use to look up environment variables.
	// If nil, then [os.Getenv] is used.
	Getenv func(key string) string
}

func (dirs *Dirs) getenv(key string) string {
	if dirs == nil || dirs.Getenv == nil {
		return os.Getenv(key)
	}
	return dirs.Getenv(key)
}

func (dirs *Dirs) home(key string, homeDefault string) (string, bool) {
	if v := dirs.getenv(key); v != "" {
		return v, true
	}
	home := dirs.getenv("HOME")
	if home == "" {
		return "", false
	}
	return path.Join(home, homeDefault), true
}

// ConfigHome returns the path to the base directory
// relative to which user-specific configuration files should be written.
func (dirs *Dirs) ConfigHome() (string, error) {
	configHome, ok := dirs.home("XDG_CONFIG_HOME", ".config")
	if !ok {
		return "", errConfigHomeNotSet
	}
	return configHome, nil
}

const defaultConfigDirs = "/etc/xdg"

// ConfigDirs returns an iterator over the preference-ordered base directories
// to search for configuration files.
func (dirs *Dirs) ConfigDirs() iter.Seq[string] {
	return func(yield func(string) bool) {
		if configHome, err := dirs.ConfigHome(); err == nil {
			if !yield(configHome) {
				return
			}
		}
		configDirs := dirs.getenv("XDG_CONFIG_DIRS")
		if configDirs == "" {
			configDirs = defaultConfigDirs
		}
		strings.SplitSeq(configDirs, ":")(yield)
	}
}

// BackwardConfigDirs returns an iterator over the reverse-preference-ordered base directories
// to search for configuration files.
func (dirs *Dirs) BackwardConfigDirs() iter.Seq[string] {
	return func(yield func(string) bool) {
		configDirs := cmp.Or(dirs.getenv("XDG_CONFIG_DIRS"), defaultConfigDirs)
		for dir := range backwardSplit(configDirs, ":") {
			if !yield(dir) {
				return
			}
		}
		if configHome, err := dirs.ConfigHome(); err == nil {
			if !yield(configHome) {
				return
			}
		}
	}
}

// DataHome returns the path to the base directory
// relative to which user-specific data files should be written.
func (dirs *Dirs) DataHome() (string, error) {
	dataHome, ok := dirs.home("XDG_DATA_HOME", ".local/share")
	if !ok {
		return "", errDataHomeNotSet
	}
	return dataHome, nil
}

const defaultDataDirs = "/usr/local/share/:/usr/share/"

// DataDirs returns an iterator over the preference-ordered base directories
// to search for data files.
func (dirs *Dirs) DataDirs() iter.Seq[string] {
	return func(yield func(string) bool) {
		if dataHome, err := dirs.DataHome(); err == nil {
			if !yield(dataHome) {
				return
			}
		}
		dataDirs := cmp.Or(dirs.getenv("XDG_DATA_DIRS"), defaultDataDirs)
		strings.SplitSeq(dataDirs, ":")(yield)
	}
}

// BackwardDataDirs returns an iterator over the reverse-preference-ordered base directories
// to search for data files.
func (dirs *Dirs) BackwardDataDirs() iter.Seq[string] {
	return func(yield func(string) bool) {
		dataDirs := cmp.Or(dirs.getenv("XDG_DATA_DIRS"), defaultDataDirs)
		for dir := range backwardSplit(dataDirs, ":") {
			if !yield(dir) {
				return
			}
		}
		if dataHome, err := dirs.DataHome(); err == nil {
			if !yield(dataHome) {
				return
			}
		}
	}
}

func backwardSplit(s string, sep string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for i, j := strings.LastIndex(s, sep), len(s); ; {
			if i < 0 {
				yield(s[:j])
				return
			}
			if !yield(s[i+len(sep) : j]) {
				return
			}
			i, j = strings.LastIndex(s[:i], sep), i
		}
	}
}

// StateHome returns the path to the base directory
// relative to which user-specific state data should be written.
func (dirs *Dirs) StateHome() (string, error) {
	stateHome, ok := dirs.home("XDG_STATE_HOME", ".local/state")
	if !ok {
		return "", errStateHomeNotSet
	}
	return stateHome, nil
}

// CacheHome returns the path to the base directory
// relative to which non-essential (cached) data should be written.
func (dirs *Dirs) CacheHome() (string, error) {
	cacheHome, ok := dirs.home("XDG_CACHE_HOME", ".cache")
	if !ok {
		return "", errCacheHomeNotSet
	}
	return cacheHome, nil
}

// RuntimeDir returns the path to the base directory
// relative to which user-specific non-essential runtime files
// and other file objects (such as sockets, named pipes, etc.)
// should be stored.
func (dirs *Dirs) RuntimeDir() (string, error) {
	v := dirs.getenv("XDG_RUNTIME_DIR")
	if v == "" {
		return "", errRuntimeDirNotSet
	}
	return v, nil
}

var (
	errConfigHomeNotSet = errors.New("$XDG_CONFIG_HOME not set")
	errDataHomeNotSet   = errors.New("$XDG_DATA_HOME not set")
	errStateHomeNotSet  = errors.New("$XDG_STATE_HOME not set")
	errCacheHomeNotSet  = errors.New("$XDG_CACHE_HOME not set")
	errRuntimeDirNotSet = errors.New("$XDG_RUNTIME_DIR not set")
)
