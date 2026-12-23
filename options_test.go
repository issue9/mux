// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package mux

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/issue9/assert/v6"
	"github.com/issue9/assert/v6/rest"
	"github.com/issue9/mux/v10/internal/cors"
)

func TestOption(t *testing.T) {
	a := assert.New(t, false)

	r := newRouter(a, "def")
	a.NotNil(r)

	r = newRouter(a, "def2", WithCORS([]string{"https://example.com"}, nil, nil, 3600, false))
	a.NotNil(r).
		Equal(r.cors.Origins, []string{"https://example.com"}).
		Nil(r.cors.AllowHeaders).
		Equal(r.cors.MaxAge, 3600)

	r = newRouter(a, "def3", WithCORS([]string{"https://example.com"}, nil, nil, 0, true))
	a.NotNil(r)

	a.Panic(func() {
		r = newRouter(a, "def4", WithCORS([]string{"*"}, nil, nil, 0, true))
	})
}

func TestRecovery(t *testing.T) {
	a := assert.New(t, false)

	p := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("panic test") })

	// 未指定 Recovery

	router := newRouter(a, "def")
	a.NotNil(router).Nil(router.recoverFunc)
	router.Get("/path", p)
	a.Panic(func() {
		w := httptest.NewRecorder()
		r := rest.Get(a, "/path").Request()
		router.ServeHTTP(w, r)
	})

	// WriterRecovery

	out := new(bytes.Buffer)
	router = newRouter(a, "def2", WithWriteRecovery(404, out))
	a.NotNil(router).NotNil(router.recoverFunc)
	router.Get("/path", p)

	a.NotPanic(func() {
		w := httptest.NewRecorder()
		r := rest.Get(a, "/path").Request()
		synctest.Test(t, func(t *testing.T) {
			a := assert.New(t, false)
			router.ServeHTTP(w, r)
			synctest.Wait()
			a.Contains(out.String(), "panic test", out.String()).
				Contains(out.String(), "options_test.go:44", out.String()).
				Equal(w.Code, 404)
		})
	})

	// LogRecovery

	out = new(bytes.Buffer)
	l := slog.New(slog.NewTextHandler(out, nil))
	router = newRouter(a, "def3", WithLogRecovery(405, l))
	a.NotNil(router).NotNil(router.recoverFunc)
	router.Get("/path", p)
	a.NotPanic(func() {
		w := httptest.NewRecorder()
		r := rest.Get(a, "/path").Request()
		router.ServeHTTP(w, r)
		a.Equal(405, w.Code)
		a.Contains(out.String(), "panic test\\n")         // 保证第一行是 panic 输出的信息
		a.Contains(out.String(), "TestRecovery.func1\\n") // 保证第二行是 panic 函数名
		a.Contains(out.String(), "options_test.go:44\\n") // 保证第三行是 panic 的行号
	})

	// StatusRecovery

	router = newRouter(a, "def4", WithStatusRecovery(406))
	a.NotNil(router).NotNil(router.recoverFunc)
	router.Get("/path", p)
	a.NotPanic(func() {
		w := httptest.NewRecorder()
		r := rest.Get(a, "/path").Request()
		router.ServeHTTP(w, r)
		a.Equal(w.Code, 406)
	})

	// 忽略 http.ErrAbortHandler

	p = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) })

	router = newRouter(a, "def5", WithStatusRecovery(406))
	a.NotNil(router).NotNil(router.recoverFunc)
	router.Get("/path", p)
	a.PanicValue(func() {
		w := httptest.NewRecorder()
		r := rest.Get(a, "/path").Request()
		router.ServeHTTP(w, r)
		a.Equal(w.Code, 200)
	}, http.ErrAbortHandler)
}

func TestHandleError(t *testing.T) {
	a := assert.New(t, false)
	p := rest.BuildHandler(a, 201, "", nil)

	// 未指定 WithHandleError 时默认 panic
	router := newRouter(a, "def")
	a.NotNil(router).NotNil(router.handleErrorFunc)
	a.Panic(func() {
		router.Get("/path/{id}/{id}", p)
	})

	// 自定义错误处理，且失败项不会被注册，不影响后续注册
	type record struct {
		name, pattern string
		methods       []string
		err           error
	}
	var recs []record
	router = newRouter(a, "def2", WithHandleError(func(name, pattern string, methods []string, err error) {
		recs = append(recs, record{name, pattern, methods, err})
	}))
	a.NotNil(router)
	a.NotPanic(func() { router.Get("/fail/{id}/{id}", p) })
	a.Length(recs, 1)
	a.StrictEqual(recs[0].name, "def2").
		StrictEqual(recs[0].pattern, "/fail/{id}/{id}").
		Equal(recs[0].methods, []string{http.MethodGet}).
		NotNil(recs[0].err)

	router.Handle("/any/{id}/{id}", p, nil)
	a.Equal(len(recs), 2).Equal(recs[1].methods, slices.Collect(AnyMethods()))

	router.Handle("/multi/{id}/{id}", p, nil, http.MethodGet, http.MethodPost)
	a.Equal(len(recs), 3).Equal(recs[2].methods, []string{http.MethodGet, http.MethodPost})

	router.Get("/path/{id}", p)
	rest.Get(a, "/path/1").Handler(router).Do().Status(201)
	rest.Get(a, "/fail/1/2").Handler(router).Do().Status(404)

	// WithRecovery 不接管注册期错误
	router = newRouter(a, "def3", WithStatusRecovery(500))
	a.Panic(func() { router.Get("/path/{id}/{id}", p) })

	// 传 nil 恢复默认 panic
	router = newRouter(a, "def4", WithHandleError(func(string, string, []string, error) {}), WithHandleError(nil))
	a.Panic(func() { router.Get("/path/{id}/{id}", p) })
}

func TestOptions_sanitize(t *testing.T) {
	a := assert.New(t, false)

	o, err := buildOption()
	a.NotError(err).
		NotNil(o).
		NotNil(o.cors)

	// URLDomain

	o, err = buildOption(func(o *options) { o.pathPrefix = "https://example.com" })
	a.NotError(err).NotNil(o).Equal(o.pathPrefix, "https://example.com")

	o, err = buildOption(func(o *options) { o.pathPrefix = "https://example.com/" })
	a.NotError(err).NotNil(o).Equal(o.pathPrefix, "https://example.com")

	o, err = buildOption(func(o *options) { o.cors = &cors.CORS{AllowCredentials: true, Origins: []string{"*"}} })
	a.Error(err).Nil(o)
}
