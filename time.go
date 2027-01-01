//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package config

import (
	"fmt"
	"time"
)

// TimeLocationSpec supports Marshaling of [time.Location] values.
type TimeLocationSpec struct {
	*time.Location
}

// See [encoding.TextMarshaler]
func (spec *TimeLocationSpec) MarshalText() ([]byte, error) {
	if spec.Location == nil {
		return []byte(""), nil
	}
	return []byte(spec.Location.String()), nil
}

// See [encoding.TextUnmarshaler]
func (spec *TimeLocationSpec) UnmarshalText(text []byte) error {
	locationString := string(text)
	if locationString == "" {
		spec.Location = nil
		return nil
	}
	parsedLocation, err := time.LoadLocation(locationString)
	if err != nil {
		return fmt.Errorf("invalid time location: '%s' (cause: %w)", locationString, err)
	}
	spec.Location = parsedLocation
	return nil
}
