// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package tree

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/mux/v10/internal/syntax"
)

func TestBuildOptionsIndexes(t *testing.T) {
	a := assert.New(t, false)
	optionsIndexesMux.Lock()
	optionsIndexes = map[int]*optionsEntity{}
	optionsIndexesMux.Unlock()

	index := methodIndexes[http.MethodGet]
	buildOptionsIndexes(index)
	a.Equal(1, len(optionsIndexes)).
		Equal(optionsIndexes[index].allow, "GET").
		Equal(optionsIndexes[index].methods, []string{"GET"})

	index = methodIndexes[http.MethodGet] + methodIndexes[http.MethodPatch]
	buildOptionsIndexes(index)
	a.Equal(2, len(optionsIndexes)).
		Equal(optionsIndexes[index].allow, "GET, PATCH").
		Equal(optionsIndexes[index].methods, []string{"GET", "PATCH"})

	// 重置为空
	optionsIndexesMux.Lock()
	optionsIndexes = map[int]*optionsEntity{}
	optionsIndexesMux.Unlock()
}

func TestTree_buildMethods(t *testing.T) {
	a := assert.New(t, false)
	tree := NewTestTree(a, false, nil, syntax.NewInterceptors())

	// delete=1
	tree.buildMethods(1, http.MethodDelete)
	a.Equal(tree.methodCount, map[string]int{http.MethodDelete: 1})
	a.Equal(tree.node.options.Load().allow, "DELETE, OPTIONS")

	// get=1,delete=2
	tree.buildMethods(1, http.MethodDelete, http.MethodGet)
	a.Equal(tree.methodCount, map[string]int{http.MethodDelete: 2, http.MethodGet: 1})
	a.Equal(tree.node.options.Load().allow, "DELETE, GET, OPTIONS")

	// get=1,delete=1
	tree.buildMethods(-1, http.MethodDelete)
	a.Equal(tree.methodCount, map[string]int{http.MethodDelete: 1, http.MethodGet: 1})
	a.Equal(tree.node.options.Load().allow, "DELETE, GET, OPTIONS")

	// get=1,delete=0
	tree.buildMethods(-1, http.MethodDelete)
	a.Equal(tree.methodCount, map[string]int{http.MethodGet: 1})
	a.Equal(tree.node.options.Load().allow, "GET, OPTIONS")

	// 通过 Remove 移除指定方法之后，计数和 Allow 报头都应该正确
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	tree2 := NewTestTree(a, false, nil, syntax.NewInterceptors())
	a.NotError(tree2.Add("/posts", h, nil, http.MethodGet, http.MethodPost))
	a.Equal(tree2.methodCount, map[string]int{http.MethodGet: 1, http.MethodPost: 1})
	a.Equal(tree2.node.options.Load().allow, "GET, OPTIONS, POST")

	tree2.Remove("/posts", http.MethodGet)
	a.Equal(tree2.methodCount, map[string]int{http.MethodPost: 1})
	a.Equal(tree2.node.options.Load().allow, "OPTIONS, POST")

	// Remove 未指定方法时，应该移除该节点上的所有方法
	tree2.Remove("/posts")
	a.Equal(tree2.methodCount, map[string]int{})
	a.Equal(tree2.node.options.Load().allow, "OPTIONS")

	// Clean 删除前缀下的所有路由之后，计数和 Allow 报头都应该正确
	tree3 := NewTestTree(a, false, nil, syntax.NewInterceptors())
	a.NotError(tree3.Add("/api/get", h, nil, http.MethodGet))
	a.NotError(tree3.Add("/api/post", h, nil, http.MethodPost))
	a.Equal(tree3.methodCount, map[string]int{http.MethodGet: 1, http.MethodPost: 1})
	a.Equal(tree3.node.options.Load().allow, "GET, OPTIONS, POST")

	tree3.Clean("/api")
	a.Equal(tree3.methodCount, map[string]int{})
	a.Equal(tree3.node.options.Load().allow, "OPTIONS")

	// Clean 只删除部分前缀，剩下的节点计数和 Allow 报头都应该正确
	tree4 := NewTestTree(a, false, nil, syntax.NewInterceptors())
	a.NotError(tree4.Add("/api/get", h, nil, http.MethodGet))
	a.NotError(tree4.Add("/api/post", h, nil, http.MethodPost))
	a.NotError(tree4.Add("/admin/delete", h, nil, http.MethodDelete))
	a.Equal(tree4.methodCount, map[string]int{
		http.MethodGet: 1, http.MethodPost: 1, http.MethodDelete: 1,
	})

	tree4.Clean("/api")
	a.Equal(tree4.methodCount, map[string]int{http.MethodDelete: 1})
	a.Equal(tree4.node.options.Load().allow, "DELETE, OPTIONS")
}
