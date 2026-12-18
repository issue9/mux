// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package mux

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/assert/v6/rest"

	"github.com/issue9/mux/v10/header"
	"github.com/issue9/mux/v10/internal/syntax"
	"github.com/issue9/mux/v10/types"
)

var (
	_ Matcher = &Hosts{}
	_ Matcher = &headerVersion{}
	_ Matcher = &pathVersion{}
)

func TestAndMatcherFunc(t *testing.T) {
	a := assert.New(t, false)

	p1 := NewPathVersion("p1", "v1")
	p2 := NewPathVersion("p2", "v2")

	m := AndMatcherFunc(p1.Match, p2.Match)
	r := rest.Get(a, "/v1/v2/path").Request()
	rs := types.NewRoute()
	ok := m.Match(r, rs)
	a.True(ok).Equal(r.URL.Path, "/path")

	m = AndMatcherFunc(p1.Match, p2.Match)
	r = rest.Get(a, "/v2/v1/path").Request()
	rs = types.NewRoute()
	ok = m.Match(r, rs)
	a.False(ok)

	// AndMatcher 中的某个 matcher 返回 false 之后，不应遗留对 request 的修改。

	m = AndMatcher(
		NewPathVersion("p1", "v1"),
		MatcherFunc(func(r *http.Request, p *types.Route) bool { return false }),
	)

	r = rest.Get(a, "/v1/path").Request()
	rs = types.NewRoute()
	a.False(m.Match(r, rs)).Equal(r.URL.Path, "/v1/path").
		Empty(rs.Get("p1")) // route 也恢复为初始值

	// AndMatcher 包含 OrMatcher

	m = AndMatcher(
		OrMatcher(
			NewPathVersion("version", "v1"),
			NewPathVersion("version", "v2"),
		),
		MatcherFunc(func(r *http.Request, route *types.Route) bool {
			return r.URL.Path == "/resource" && route.MustString("version", "") == "/v2"
		}),
	)

	r = rest.Get(a, "/v2/resource").Request()
	route := types.NewRoute()
	a.True(m.Match(r, route)).
		Equal(r.URL.Path, "/resource").
		Equal(route.MustString("version", ""), "/v2")
}

func TestOrMatcherFunc(t *testing.T) {
	a := assert.New(t, false)

	p1 := NewPathVersion("p1", "v1")
	p2 := NewPathVersion("p2", "v2")

	m := OrMatcherFunc(p1.Match, p2.Match)
	r := rest.Get(a, "/v1/v2/path").Request()
	ps := types.NewRoute()
	ok := m.Match(r, ps)
	a.True(ok).Equal(r.URL.Path, "/v2/path")

	m = OrMatcherFunc(p1.Match, p2.Match)
	r = rest.Get(a, "/v2/v1/path").Request()
	ps = types.NewRoute()
	ok = m.Match(r, ps)
	a.True(ok).Equal(r.URL.Path, "/v1/path")

	m = OrMatcherFunc(p1.Match, p2.Match)
	r = rest.Get(a, "/v111/v2/v1/path").Request()
	ps = types.NewRoute()
	ok = m.Match(r, ps)
	a.False(ok)

	// OrMatcher 包含 AndMatcher

	route := types.NewRoute()
	route.Path = "/initial"
	route.Set("existing", "value")
	m = OrMatcher(
		AndMatcher(
			NewPathVersion("version", "v1"),
			MatcherFunc(func(*http.Request, *types.Route) bool { return false }),
		),
		AndMatcher(
			MatcherFunc(func(r *http.Request, route *types.Route) bool {
				return r.URL.Path == "/v1/resource" &&
					route.Path == "/initial" &&
					route.MustString("existing", "") == "value" &&
					!route.Exists("version")
			}),
			NewPathVersion("version", "v1"),
		),
	)
	r = rest.Get(a, "/v1/resource").Request()
	a.True(m.Match(r, route)).
		Equal(r.URL.Path, "/resource").
		Equal(route.Path, "/initial").
		Equal(route.MustString("existing", ""), "value").
		Equal(route.MustString("version", ""), "/v1")
}

func TestHost_RegisterInterceptor(t *testing.T) {
	a := assert.New(t, false)

	h := NewHosts(true)
	a.NotNil(h)
	h.RegisterInterceptor(syntax.MatchWord, "\\d+")
	h.Add("{sub:\\d+}.example.com")

	r := rest.Get(a, "http://sub--1.example.com/test").Request()
	ps := types.NewRoute()
	a.False(h.Match(r, ps))

	// 将 \\d+ 注册为任意非空字符
	r = rest.Get(a, "http://sub.example.com/test").Request()
	ps = types.NewRoute()
	ok := h.Match(r, ps)
	a.True(ok).Equal(ps.MustString("sub", "def"), "sub")
}

func TestHosts_Match(t *testing.T) {
	a := assert.New(t, false)

	h := NewHosts(true, "caixw.io", "caixw.oi", "{sub}.example.com")
	a.NotNil(h)

	r := rest.Get(a, "http://caixw.io/test").Request()
	ps := types.NewRoute()
	a.True(h.Match(r, ps)).Zero(ps.Count())

	r = rest.Get(a, "https://caixw.io/test").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps)).Zero(ps.Count())

	r = rest.Get(a, "https://CAIXW.io/test").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps)).Zero(ps.Count())

	// 泛域名
	r = rest.Get(a, "https://xx.example.com/test").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps)).Equal(ps.MustString("sub", "yy"), "xx")

	// 泛域名
	r = rest.Get(a, "https://xx.yy.example.com/test").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps)).Equal(ps.MustString("sub", "yy"), "xx.yy")

	// 带端口
	r = rest.Get(a, "http://caixw.io:88/test").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps)).Zero(ps.Count())

	// 访问不允许的域名
	r = rest.Get(a, "http://sub.caixw.io/test").Request()
	ps = types.NewRoute()
	a.False(h.Match(r, ps))

	// 访问不允许的域名
	r = rest.Get(a, "http://sub.1eample.com/test").Request()
	ps = types.NewRoute()
	a.False(h.Match(r, ps))
}

func TestNewHosts(t *testing.T) {
	a := assert.New(t, false)

	h := NewHosts(false)
	a.NotNil(h)

	h = NewHosts(true, "{sub}.example.com")
	a.NotNil(h)

	// 相同的值
	a.Panic(func() {
		NewHosts(true, "{sub}.example.com", "{sub}.example.com")
	})
}

func TestHosts_Add_Delete(t *testing.T) {
	a := assert.New(t, false)

	h := NewHosts(true)
	a.NotNil(h)

	h.Add("xx.example.com")
	a.Panic(func() {
		h.Add("xx.example.com")
	})
	h.Add("{sub}.example.com")
	a.Panic(func() {
		h.Add("{sub}.example.com")
	})

	// delete xx.example.com
	r := rest.Get(a, "https://xx.example.com/api/path").Request()
	ps := types.NewRoute()
	a.True(h.Match(r, ps)).Zero(ps.Count())

	// 删除 xx.example.com，则适配到 {sub}.example.com
	h.Delete("xx.example.com")
	r = rest.Get(a, "https://xx.example.com/api/path").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps))

	// delete {sub}.example.com
	h.Delete("{sub}.example.com")
	r = rest.Get(a, "https://zzz.example.com/api/path").Request()
	ps = types.NewRoute()
	a.False(h.Match(r, ps))

	// 大小写

	h = NewHosts(false, "EXAMPLE.COM")
	a.NotNil(h)

	r = rest.Get(a, "https://example.com/api/path").Request()
	ps = types.NewRoute()
	a.True(h.Match(r, ps))

	// 以大写形式删除，应当生效
	h.Delete("EXAMPLE.COM")
	r = rest.Get(a, "https://example.com/api/path").Request()
	ps = types.NewRoute()
	a.False(h.Match(r, ps))
}

func TestHeaderVersion_Match(t *testing.T) {
	a := assert.New(t, false)

	h := NewHeaderVersion("version", "", nil, "1.0", "2.0", "3.0")

	// 相同版本号
	r := rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()
	ps := types.NewRoute()
	ok := h.Match(r, ps)
	a.True(ok).Equal(ps.MustString("version", "not-exists"), "1.0")

	// 相同版本号，未指定 paramName
	h = NewHeaderVersion("", "", nil, "1.0", "2.0", "3.0")
	r = rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.True(ok)

	// 空版本
	r = rest.Get(a, "https://not.exists/test").
		Header(header.Accept, "application/json; version=").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 不同版本
	r = rest.Get(a, "https://not.exists/test").
		Header(header.Accept, "application/json; version = 2").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 未指定版本
	r = rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 未指定 media type
	r = rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, ";version=1.0").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 未指定 Accept
	r = rest.Get(a, "https://caixw.io/test").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 空值，不匹配任何内容

	h = NewHeaderVersion("", "", nil)
	r = rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 空版本
	r = rest.Get(a, "https://not.exists/test").
		Header(header.Accept, "application/json; version=").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 不同版本
	r = rest.Get(a, "https://not.exists/test").
		Header(header.Accept, "application/json; version=2").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	r = rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)
}

func TestPathVersion_Match(t *testing.T) {
	a := assert.New(t, false)

	h := NewPathVersion("version", "v3", "/v2", "/v1")

	a.Panic(func() {
		NewPathVersion("version", "", "v3")
	})

	// 相同版本号
	r := rest.Get(a, "https://caixw.io/v1/test").Request()
	ps := types.NewRoute()
	ok := h.Match(r, ps)
	a.True(ok)
	a.Equal(r.URL.Path, "/test").
		Equal(ps.MustString("version", "not-found"), "/v1")

	// 相同版本号，未指定 key
	h = NewPathVersion("", "v3", "/v2", "/v1")
	r = rest.Get(a, "https://caixw.io/v1/test").Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.True(ok)
	a.Equal(r.URL.Path, "/test")

	// 空版本
	r = rest.Get(a, "https://caixw.io/test").Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)
	a.Equal(r.URL.Path, "/test")

	// 不同版本
	r = rest.Get(a, "https://caixw.io/v111/test").Request()
	a.NotNil(r)
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)
	a.Equal(r.URL.Path, "/v111/test")

	// 空值，不匹配任何内容

	h = NewPathVersion("version")
	r = rest.Get(a, "https://caixw.io/test").
		Header(header.Accept, "application/json; version=1.0").
		Request()
	ps = types.NewRoute()
	ok = h.Match(r, ps)
	a.False(ok)

	// 入参不会被修改

	versions := []string{"v1", "v2"}
	_ = NewPathVersion("version", versions...)
	a.Equal(versions, []string{"v1", "v2"})
}
