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

package xdgdir_test

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"

	"zombiezen.com/go/xdgdir"
)

// This example uses [xdgdir.ConfigHome] to write a configuration file.
func ExampleConfigHome() {
	configDir, err := xdgdir.ConfigHome()
	if err != nil {
		log.Fatal(err)
	}
	appConfigDir := filepath.Join(configDir, "foo")
	if err := os.MkdirAll(appConfigDir, 0o700); err != nil {
		log.Fatal(err)
	}
	configFile := filepath.Join(appConfigDir, "config.txt")
	content := []byte("Hello, World!\n")
	if err := os.WriteFile(configFile, content, 0o600); err != nil {
		log.Fatal(err)
	}
}

// This example uses [xdgdir.ConfigDirs]
// to read the first configuration file that it finds.
func ExampleConfigDirs() {
	var config struct {
		Value string `json:"value"`
	}

	configDirs, err := xdgdir.ConfigDirs()
	if err != nil {
		log.Fatal(err)
	}
	for configDir := range configDirs {
		configFile := filepath.Join(configDir, "foo", "config.json")
		configData, err := os.ReadFile(configFile)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Fatal(err)
			}
			continue
		}
		if err := json.Unmarshal(configData, &config); err != nil {
			log.Fatal(err)
		}
		// Stop after first successful file.
		break
	}
}

// This example uses [xdgdir.BackwardConfigDirs]
// to merge all configuration files into a single value.
func ExampleBackwardConfigDirs() {
	var config struct {
		Value string `json:"value"`
	}

	configDirs, err := xdgdir.BackwardConfigDirs()
	if err != nil {
		log.Fatal(err)
	}
	for configDir := range configDirs {
		configFile := filepath.Join(configDir, "foo", "config.json")
		configData, err := os.ReadFile(configFile)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Println(err)
			}
			continue
		}
		if err := json.Unmarshal(configData, &config); err != nil {
			log.Println(err)
		}
	}
}

// This example uses [xdgdir.DataHome] to write a data file.
func ExampleDataHome() {
	configDir, err := xdgdir.DataHome()
	if err != nil {
		log.Fatal(err)
	}
	appConfigDir := filepath.Join(configDir, "foo")
	if err := os.MkdirAll(appConfigDir, 0o700); err != nil {
		log.Fatal(err)
	}
	configFile := filepath.Join(appConfigDir, "hello.txt")
	content := []byte("Hello, World!\n")
	if err := os.WriteFile(configFile, content, 0o600); err != nil {
		log.Fatal(err)
	}
}

// This example uses [xdgdir.DataDirs]
// to read the first data file that it finds.
func ExampleDataDirs() {
	var parsedData struct {
		Value string `json:"value"`
	}

	configDirs, err := xdgdir.DataDirs()
	if err != nil {
		log.Fatal(err)
	}
	for configDir := range configDirs {
		configFile := filepath.Join(configDir, "foo", "data.json")
		configData, err := os.ReadFile(configFile)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Fatal(err)
			}
			continue
		}
		if err := json.Unmarshal(configData, &parsedData); err != nil {
			log.Fatal(err)
		}
		// Stop after first successful file.
		break
	}
}
