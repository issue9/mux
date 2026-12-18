// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package mux

import (
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"github.com/issue9/mux/v10/header"
	"github.com/issue9/mux/v10/internal/syntax"
	"github.com/issue9/mux/v10/internal/tree"
	"github.com/issue9/mux/v10/types"
)

type (
	// Matcher 验证一个请求是否符合要求
	//
	// Matcher 用于路由项的前置判断，用于对路由项进行归类，
	// 符合同一个 Matcher 的路由项，再各自进行路由。比如按域名进行分组路由。
	Matcher interface {
		// Match 验证请求是否符合当前对象的要求
		//
		// 如果返回 false，那么不应当对参所指向的内容作修改，否则可能影响后续的判断。
		Match(*http.Request, *types.Route) bool
	}

	MatcherFunc func(*http.Request, *types.Route) bool

	// Hosts 限定域名的匹配工具
	Hosts struct {
		i    *syntax.Interceptors
		tree *tree.Tree[any]
	}

	pathVersion struct {
		paramName string
		versions  []string // 匹配的版本号列表，需要以 / 作分隔，比如 /v3/  /v4/  /v11/
	}

	headerVersion struct {
		paramName string
		acceptKey string
		versions  []string
		errlog    func(error)
	}
)

func (f MatcherFunc) Match(r *http.Request, p *types.Route) bool { return f(r, p) }

func anyRouter(*http.Request, *types.Route) bool { return true }

// AndMatcher 按顺序符合每一个要求
//
// 前一个对象返回的实例将作为下一个对象的输入参数。
//
// NOTE: 若其中一个 matcher 返回 false，会还原各 matcher 对 request 的修改，
// 避免半途失败的组合污染后续的匹配流程。
func AndMatcher(m ...Matcher) Matcher {
	return MatcherFunc(func(r *http.Request, route *types.Route) bool {
		oldReq := r.Clone(r.Context())
		oldRot := route.Clone()
		for _, mm := range m {
			if !mm.Match(r, route) {
				*r = *oldReq
				route.Restore(oldRot)
				return false
			}
		}
		return true
	})
}

// OrMatcher 仅需符合一个要求
func OrMatcher(m ...Matcher) Matcher {
	return MatcherFunc(func(r *http.Request, route *types.Route) bool {
		oldRot := route.Clone()
		oldReq := r.Clone(r.Context())
		for _, mm := range m {
			if ok := mm.Match(r, route); ok {
				return true
			}
		}
		route.Restore(oldRot) // 恢复 Route
		*r = *oldReq
		return false
	})
}

// AndMatcherFunc 需同时符合每一个要求
func AndMatcherFunc(f ...func(*http.Request, *types.Route) bool) Matcher {
	return AndMatcher(f2i(f...)...)
}

// OrMatcherFunc 仅需符合一个要求
func OrMatcherFunc(f ...func(*http.Request, *types.Route) bool) Matcher {
	return OrMatcher(f2i(f...)...)
}

func f2i(f ...func(*http.Request, *types.Route) bool) []Matcher {
	ms := make([]Matcher, 0, len(f))
	for _, ff := range f {
		ms = append(ms, MatcherFunc(ff))
	}
	return ms
}

// NewHosts 声明新的 [Hosts] 实例
func NewHosts(lock bool, domain ...string) *Hosts {
	i := syntax.NewInterceptors()
	f := func(types.Node) any { return nil }
	t := tree.New("host", lock, i, nil, f, f, f)
	h := &Hosts{tree: t, i: i}
	h.Add(domain...)
	return h
}

// RegisterInterceptor 注册拦截器
//
// NOTE: 拦截器只有在注册之后添加的域名才有效果。
func (hs *Hosts) RegisterInterceptor(f types.InterceptorFunc, name ...string) { hs.i.Add(f, name...) }

func (hs *Hosts) Match(r *http.Request, route *types.Route) bool {
	h := r.Host // r.URL.Hostname() 可能为空，r.Host 一直有值！
	if i := strings.LastIndexByte(h, ':'); i != -1 && validOptionalPort(h[i:]) {
		h = h[:i]
	}
	if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") { // ipv6
		h = h[1 : len(h)-1]
	}

	old := route.Clone() // hs.tree.Handler 会调用 route.SetRouterName，所以保存整个对象
	route.Path = strings.ToLower(h)
	_, _, exists := hs.tree.Handler(route, http.MethodGet)
	if !exists {
		route.Restore(old)
	}
	return exists
}

// 源自 https://github.com/golang/go/blob/d8762b2f4532cc2e5ec539670b88bbc469a13938/src/net/url/url.go#L769
func validOptionalPort(port string) bool {
	if port == "" {
		return true
	}
	if port[0] != ':' {
		return false
	}
	for _, b := range port[1:] {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

// Add 添加新的域名
//
// 域名的格式和路由的语法格式是一样的，比如：
//
//	api.example.com
//	{sub:[a-z]+}.example.com
//
// 如果存在命名参数，也可以通过也可通过 [types.Params] 接口获取。
// 当语法错误时，会触发 panic，可通过 [CheckSyntax] 检测语法的正确性。
func (hs *Hosts) Add(domain ...string) {
	for _, d := range domain {
		err := hs.tree.Add(strings.ToLower(d), hs.emptyHandlerFunc, nil, http.MethodGet)
		if err != nil {
			panic(err)
		}
	}
}

func (hs *Hosts) Delete(domain string) { hs.tree.Remove(strings.ToLower(domain)) }

func (hs *Hosts) emptyHandlerFunc() {}

// NewPathVersion 声明匹配路径中版本号的 [Matcher] 实例
//
// param 将版本号作为参数保存到上下文中是的名称，如果不需要保存参数，可以设置为空值；
// version 版本的值，可以为空，表示匹配任意值，不要修改该值；
//
// NOTE: 会修改 [http.Request.URL.Path] 的值，去掉匹配的版本号路径部分，比如：
//
//	/v1/path.html
//
// 如果匹配 v1 版本，会修改为：
//
//	/path.html
func NewPathVersion(param string, version ...string) Matcher {
	// 不能在入参切片上原地规范化，否则会修改调用方持有的数据。
	versions := make([]string, len(version))
	for i, v := range version {
		if v == "" {
			panic("参数 v 不能为空值")
		}

		if v[0] != '/' {
			v = "/" + v
		}
		if v[len(v)-1] != '/' {
			v += "/"
		}
		versions[i] = v
	}

	return &pathVersion{paramName: param, versions: versions}
}

// NewHeaderVersion 声明匹配报头 Accept 中版本号的 [Matcher] 实现
//
// param 将版本号作为参数保存到上下文中时的名称，如果不需要保存参数，可以设置为空值；
// errlog 错误日志输出通道，如果为空则采用 [slog.Error]；
// key 表示在 accept 报头中的表示版本号的参数名，如果为空则采用 version；
// version 版本的值，可能为空，表示匹配任意值；
func NewHeaderVersion(param, key string, errlog func(error), version ...string) Matcher {
	if key == "" {
		key = "version"
	}

	if errlog == nil {
		errlog = func(err error) { slog.Error(err.Error()) }
	}

	return &headerVersion{
		paramName: param,
		acceptKey: key,
		versions:  version,
		errlog:    errlog,
	}
}

func (v *headerVersion) Match(r *http.Request, route *types.Route) bool {
	header := r.Header.Get(header.Accept)
	if header == "" {
		return false
	}

	_, ps, err := mime.ParseMediaType(header)
	if err != nil {
		v.errlog(err)
		return false
	}

	ver := ps[v.acceptKey]
	for _, vv := range v.versions {
		if vv == ver {
			if v.paramName != "" {
				route.Set(v.paramName, vv)
			}
			return true
		}
	}
	return false
}

func (v *pathVersion) Match(r *http.Request, route *types.Route) bool {
	p := r.URL.Path
	for _, ver := range v.versions {
		if strings.HasPrefix(p, ver) {
			vv := ver[:len(ver)-1]

			r.URL.Path = strings.TrimPrefix(p, vv)
			if v.paramName != "" {
				route.Set(v.paramName, vv)
			}

			return true
		}
	}
	return false
}
