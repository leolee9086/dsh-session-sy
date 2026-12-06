package main

// 拿基准里某一条的 blockDOM 直接喂给 Lute，验证 Go 侧的输出与中间状态。
// 只用来核对行为，不参与构建。
//
// 用法：go run ./godebug <基准.json> <example>

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/88250/lute"
	"github.com/88250/lute/ast"
)

type testcase struct {
	Example  int    `json:"example"`
	Markdown string `json:"markdown"`
	BlockDOM string `json:"blockDOM"`
}

func main() {
	if len(os.Args) != 3 {
		panic("用法: godebug <基准.json> <example>")
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var cases []testcase
	if err = json.Unmarshal(raw, &cases); err != nil {
		panic(err)
	}
	ex, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	var dom string
	var found bool
	for _, c := range cases {
		if c.Example == ex {
			dom, found = c.BlockDOM, true
			break
		}
	}
	if !found {
		panic(fmt.Sprintf("找不到样例 %d", ex))
	}
	l := lute.New()

	tree := l.BlockDOM2Tree(dom)
	ast.Walk(tree.Root, func(n *ast.Node, entering bool) ast.WalkStatus {
		if !entering {
			return ast.WalkContinue
		}
		fmt.Printf("type=%v tokens=%q textmark=%q tokenlen=%d\n",
			n.Type, n.Tokens, n.TextMarkTextContent, n.TokenLen())
		return ast.WalkContinue
	})

	fmt.Printf("MD: %q\n", l.BlockDOM2Md(dom))
}
