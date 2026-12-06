// 输出表格的 Vditor DOM 及其转回的 Markdown，用于核对列宽。
// 参数为 "-" 时从标准输入读（DOM 里带双引号，走命令行会被 PowerShell 吃掉）；
// 参数以 '<' 开头当 DOM 直接喂；否则先 Md2VditorDOM。
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/88250/lute"
)

func main() {
	if len(os.Args) < 2 {
		panic("用法: tablewidth <-|markdown|DOM>")
	}
	input := os.Args[1]
	l := lute.New()
	var dom string
	switch {
	case input == "-":
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			panic(err)
		}
		dom = string(data)
	case strings.HasPrefix(input, "<"):
		dom = input
	default:
		dom = l.Md2VditorDOM(input)
		fmt.Printf("DOM  : %q\n", dom)
	}
	fmt.Printf("DOMLEN: %d\n", len(dom))
	fmt.Printf("V2MD : %q\n", l.VditorDOM2Md(dom))
}
