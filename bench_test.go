// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package mux

import (
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/assert/v6/rest"

	"github.com/issue9/mux/v10/header"
	"github.com/issue9/mux/v10/types"
)

func BenchmarkHosts_Match(b *testing.B) {
	a := assert.New(b, false)
	h := NewHosts(true, "caixw.io", "caixw.oi", "*.example.com")
	a.NotNil(h)
	r := rest.Get(a, "https://caixw.io/test").Request()

	ps := types.NewRoute()
	for b.Loop() {
		a.True(h.Match(r, ps))
	}
}

func BenchmarkHeaderVersionWithoutKey_Match(b *testing.B) {
	a := assert.New(b, false)
	b.ReportAllocs()

	h := NewHeaderVersion("", "version", nil, "3.0", "4.0", "1.0", "2.0")
	r := rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()

	ps := types.NewRoute()
	for b.Loop() {
		a.True(h.Match(r, ps))
	}
}

func BenchmarkHeaderVersionWithKey_Match(b *testing.B) {
	a := assert.New(b, false)
	b.ReportAllocs()

	h := NewHeaderVersion("version", "", nil, "3.0", "4.0", "1.0", "2.0")
	r := rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()

	ps := types.NewRoute()
	for b.Loop() {
		a.True(h.Match(r, ps))
	}
}

func BenchmarkPathVersionWithoutKey_Match(b *testing.B) {
	a := assert.New(b, false)
	b.ReportAllocs()

	h := NewPathVersion("", "v4", "v3", "v1/", "/v2")
	ps := types.NewRoute()
	for b.Loop() {
		r := rest.Get(a, "https://caixw.io/v1/test").Request()
		a.True(h.Match(r, ps))
	}
}

func BenchmarkPathVersionWithKey_Match(b *testing.B) {
	a := assert.New(b, false)
	b.ReportAllocs()

	h := NewPathVersion("version", "v4", "v3", "v1/", "/v2")
	ps := types.NewRoute()
	for b.Loop() {
		r := rest.Get(a, "https://caixw.io/v1/test").Request()
		a.True(h.Match(r, ps))
	}
}
