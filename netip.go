//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package config

import (
	"fmt"
	"net/netip"
)

// AddrSpec supports Marshaling of [netip.Addr] values.
type AddrSpec struct {
	netip.Addr
}

// See [encoding.TextMarshaler]
func (spec AddrSpec) MarshalText() ([]byte, error) {
	return []byte(spec.String()), nil
}

// See [encoding.TextUnmarshaler]
func (spec *AddrSpec) UnmarshalText(text []byte) error {
	addrString := string(text)
	if addrString == "" {
		spec.Addr = netip.Addr{}
		return nil
	}
	parsedAddr, err := netip.ParseAddr(addrString)
	if err != nil {
		return fmt.Errorf("invalid network address: '%s' (cause: %w)", addrString, err)
	}
	spec.Addr = parsedAddr
	return nil
}

// NetworkSpec supports Marshaling of [netip.Prefix] values.
type NetworkSpec struct {
	netip.Prefix
}

// See [encoding.TextMarshaler]
func (spec *NetworkSpec) MarshalText() ([]byte, error) {
	return []byte(spec.Prefix.String()), nil
}

// See [encoding.TextUnmarshaler]
func (spec *NetworkSpec) UnmarshalText(text []byte) error {
	networkString := string(text)
	if networkString == "" {
		spec.Prefix = netip.Prefix{}
		return nil
	}
	parsedNetwork, err := netip.ParsePrefix(networkString)
	if err != nil {
		return fmt.Errorf("invalid network: '%s' (cause: %w)", networkString, err)
	}
	spec.Prefix = parsedNetwork
	return nil
}

// NetworkSpecs defines an array of [NetworkSpec]s.
type NetworkSpecs []NetworkSpec

// Prefixes returns the [netip.Prefix]es contained in this
// array.
func (specs NetworkSpecs) Prefixes() []netip.Prefix {
	networks := make([]netip.Prefix, 0, len(specs))
	for _, spec := range specs {
		networks = append(networks, spec.Prefix)
	}
	return networks
}
