package main

// renderprobe 是渲染器侧的基准生成器：用真正的 Go Lute 算出每种渲染方法的期望输出。
//
// 为什么不能只用 lute.min.js 当判据：Vditor 4.0.1 内置的是 lute.min.js 1.7.6，
// 而思源内核和本模块缓存都是 1.7.9。两个版本在渲染细节上真的不一样
// （例如表格对齐 1.7.6 输出 align="left"，1.7.9 改成 style="text-align: left"）。
// 拿 1.7.6 的二进制去判 1.7.9 的移植，会凭空造出一批假差异，
// 所以渲染器等价测试一律以本工具为准；lute.min.js 只用来单独核对 Vditor 兼容性。
//
// 用法：renderprobe <用例.json> <输出.json> [配置名]
// 配置名：
//   vditor   —— 逐项对齐 Vditor 的 src/ts/markdown/setLute.ts（默认）
//   siyuan   —— 逐项对齐思源 kernel/util/lute.go 的 NewLute()
//   default  —— lute.New() 的原始默认值
//
// 输出每条用例的 md2html / vditor / ir / sv / json 五个字段。

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/88250/lute"
)

type testcase struct {
	Example  int    `json:"example"`
	Section  string `json:"section"`
	File     string `json:"file"`
	Markdown string `json:"markdown"`
}

// safeCall 把一次探针调用包起来，panic 记成标记而不是让整个基准生成挂掉。
//
// 有些方法在特定配置下会把 Lute 自己搞崩（例如 default 配置下的 Md2BlockDOM
// 遇到链接引用定义时 renderLinkRefDef 解空指针），那是 Lute 自己的行为，
// 基准里要如实留下来，而不是假装这条用例不存在。
func safeCall(fn func() string) (out string) {
	defer func() {
		if r := recover(); nil != r {
			out = fmt.Sprintf("!!panic: %v", r)
		}
	}()
	return fn()
}

type fixture struct {
	Example  int    `json:"example"`
	Section  string `json:"section"`
	File     string `json:"file"`
	Markdown string `json:"markdown"`
	Md2html  string `json:"md2html"`
	Vditor   string `json:"vditor"`
	Ir       string `json:"ir"`
	Sv       string `json:"sv"`
	JSON     string `json:"json"`

	// 下面这批是双向转换、格式化与编辑态渲染。
	// 都不在原来的渲染器判据里，单独成列，方便分别算通过率。
	Format        string `json:"format"`
	Vditor2Md     string `json:"vditor2md"`
	Vditor2HTML   string `json:"vditor2html"`
	Ir2Md         string `json:"ir2md"`
	Ir2HTML       string `json:"ir2html"`
	HTML2Md       string `json:"html2md"`
	SpinVditor    string `json:"spinVditor"`
	SpinIr        string `json:"spinIr"`
	SpinSv        string `json:"spinSv"`
	BlockDOM      string `json:"blockDOM"`
	BlockDOM2Md   string `json:"blockDOM2md"`
	BlockDOM2HTML string `json:"blockDOM2html"`
}

// newVditorLute 逐项对照 Vditor 的 setLute.ts。
//
// 这里只设 setLute 里真的会设的项；setLute 里没有 SetVditorWYSIWYG，
// 因为那个开关会改变解析器行为（链接目标保留反斜杠），而 Vditor 从不设它。
func newVditorLute() *lute.Lute {
	l := lute.New()
	l.SetEmojiSite("https://cdn.jsdelivr.net/npm/vditor/dist/images/emoji")
	l.SetHeadingAnchor(true)
	l.SetInlineMathAllowDigitAfterOpenMarker(true)
	l.SetAutoSpace(true)
	l.SetCallout(true)
	l.SetInlineMath(true)
	l.SetToC(true)
	l.SetFootnotes(true)
	l.SetFixTermTypo(true)
	l.SetVditorCodeBlockPreview(true)
	l.SetVditorMathBlockPreview(true)
	l.SetSanitize(true)
	l.SetChineseParagraphBeginningSpace(false)
	l.SetRenderListStyle(false)
	l.SetGFMAutoLink(true)
	l.SetImageLazyLoading("")
	l.SetSup(true)
	l.SetSub(true)
	return l
}

// newSiYuanLute 逐项对照思源 kernel/util/lute.go 的 NewLute()。
func newSiYuanLute() *lute.Lute {
	l := lute.New()
	l.ParseOptions.KeepEscaped = true
	l.SetTextMark(true)
	l.SetProtyleWYSIWYG(true)
	l.SetBlockRef(true)
	l.SetFileAnnotationRef(true)
	l.SetKramdownIAL(true)
	l.SetTag(true)
	l.SetSuperBlock(true)
	l.SetCustomBlock(true)
	l.SetImgPathAllowSpace(true)
	l.SetGitConflict(true)
	l.SetInlineAsterisk(true)
	l.SetInlineUnderscore(true)
	l.SetSup(true)
	l.SetSub(true)
	l.SetInlineMath(true)
	l.SetGFMStrikethrough(true)
	l.SetFullWidthStrikethrough(false)
	l.SetMark(true)
	l.SetInlineMathAllowDigitAfterOpenMarker(true)
	l.SetGFMStrikethrough1(false)
	l.SetFootnotes(false)
	l.SetToC(false)
	l.SetIndentCodeBlock(false)
	l.SetParagraphBeginningSpace(true)
	l.SetAutoSpace(false)
	l.SetHeadingID(false)
	l.SetSetext(false)
	l.SetYamlFrontMatter(false)
	l.SetLinkRef(false)
	l.SetCodeSyntaxHighlight(false)
	l.SetSanitize(true)
	l.SetUnorderedListMarker("-")
	l.SetCallout(true)
	l.SetTabs(true)
	l.SetDataTask(true)
	l.SetArbitraryTaskListItemMarker(true)
	l.SetExportNormalizeTaskListMarker(false)
	l.SetEnsureListItemParagraph(true)
	return l
}

func main() {
	if len(os.Args) < 3 {
		panic("用法: renderprobe <用例.json> <输出.json> [vditor|siyuan|default]")
	}
	bytes, err := os.ReadFile(os.Args[1])
	if nil != err {
		panic(err)
	}
	var cases []testcase
	if err = json.Unmarshal(bytes, &cases); nil != err {
		panic(err)
	}
	config := "vditor"
	if 3 < len(os.Args) {
		config = os.Args[3]
	}
	var l *lute.Lute
	switch config {
	case "vditor":
		l = newVditorLute()
	case "siyuan":
		l = newSiYuanLute()
	case "default":
		l = lute.New()
	case "noial":
		// 显式关掉块级 IAL，用来验证那个开关到底管不管用
		l = lute.New()
		l.ParseOptions.KramdownBlockIAL = false
		l.ParseOptions.KramdownSpanIAL = false
	case "ial":
		l = lute.New()
		l.ParseOptions.KramdownBlockIAL = true
	default:
		panic("未知配置名: " + config)
	}

	out := make([]fixture, 0, len(cases))
	// 把关键开关打出来，免得靠读代码猜默认值
	println("KramdownBlockIAL:", l.ParseOptions.KramdownBlockIAL,
		"KramdownSpanIAL:", l.ParseOptions.KramdownSpanIAL,
		"CodeSyntaxHighlight:", l.RenderOptions.CodeSyntaxHighlight)
	for _, c := range cases {
		f := fixture{Example: c.Example, Section: c.Section, File: c.File, Markdown: c.Markdown}
		// 渲染列也过 safeCall：有些配置（比如开 KramdownBlockIAL 的思源配置）
		// 会在解析器里就把 Lute 搞崩，不该让整份基准生成挂掉。
		f.Md2html = safeCall(func() string { return l.Md2HTML(c.Markdown) })
		f.Vditor = safeCall(func() string { return l.Md2VditorDOM(c.Markdown) })
		f.Ir = safeCall(func() string { return l.Md2VditorIRDOM(c.Markdown) })
		f.Sv = safeCall(func() string { return l.Md2VditorSVDOM(c.Markdown) })
		f.JSON = safeCall(func() string { return l.RenderJSON(c.Markdown) })

		// 双向转换：先渲染成 DOM，再从 DOM 转回去，这样比只测“渲染”多一层。
		// 下面这些在 default 配置下都有可能把 Lute 自己搞崩（已实测两个），全部过 safeCall。
		f.Format = safeCall(func() string { return l.FormatStr("", c.Markdown) })
		f.Vditor2Md = safeCall(func() string { return l.VditorDOM2Md(f.Vditor) })
		f.Vditor2HTML = safeCall(func() string { return l.VditorDOM2HTML(f.Vditor) })
		f.Ir2Md = safeCall(func() string { return l.VditorIRDOM2Md(f.Ir) })
		f.Ir2HTML = safeCall(func() string { return l.VditorIRDOM2HTML(f.Ir) })
		f.HTML2Md = safeCall(func() string { return l.HTML2Md(f.Md2html) })
		// 编辑态（Spin）：把渲染结果再喂回去，得到编辑中的 DOM
		f.SpinVditor = safeCall(func() string { return l.SpinVditorDOM(f.Vditor) })
		f.SpinIr = safeCall(func() string { return l.SpinVditorIRDOM(f.Ir) })
		f.SpinSv = safeCall(func() string { return l.SpinVditorSVDOM(c.Markdown) })
		// 思源的块级 DOM（default 配置下 Lute 自己会对某些输入 panic，靠 safeCall 留下记录）
		f.BlockDOM = safeCall(func() string { return l.Md2BlockDOM(c.Markdown, false) })
		f.BlockDOM2Md = safeCall(func() string { return l.BlockDOM2Md(f.BlockDOM) })
		f.BlockDOM2HTML = safeCall(func() string { return l.BlockDOM2HTML(f.BlockDOM) })
		out = append(out, f)
	}
	b, err := json.MarshalIndent(out, "", " ")
	if nil != err {
		panic(err)
	}
	if err = os.WriteFile(os.Args[2], b, 0644); nil != err {
		panic(err)
	}
	println("config:", config, "cases:", len(out))
}
