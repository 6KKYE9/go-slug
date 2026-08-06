// go-slug 把标题/中文文本转成 URL 友好的 slug（英文小写、连字符连接）。
// 子命令：
//   (默认) <文本>           直接转换
//   -sep <字符>            自定义分隔符（默认 -）
//   -lower false           不大写转小写（默认转）
// 例：
//   go run . "Hello, 世界！Go 编程"
//   go run . -sep _ "My First Post"
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	sep := flag.String("sep", "-", "分隔符")
	lower := flag.Bool("lower", true, "是否转小写")
	flag.Parse()

	text := strings.Join(flag.Args(), " ")
	if text == "" {
		fmt.Println("用法: go-slug <文本>  [-sep -] [-lower true]")
		os.Exit(1)
	}
	fmt.Println(slugify(text, *sep, *lower))
}

// slugify 把任意文本转成 slug：
// 1) 中文、字母、数字保留；2) 其他字符当分隔；3) 折叠多余分隔符；4) 去首尾分隔符。
func slugify(text, sep string, lower bool) string {
	var b strings.Builder
	prevSep := false
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			// 中文逐字保留（slug 保留中文也可读，且对中文 URL 友好）。
			if prevSep && b.Len() > 0 {
				b.WriteString(sep)
			}
			b.WriteRune(r)
			prevSep = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if prevSep && b.Len() > 0 {
				b.WriteString(sep)
			}
			if lower {
				r = unicode.ToLower(r)
			}
			b.WriteRune(r)
			prevSep = false
		default:
			prevSep = true
		}
	}
	out := b.String()
	// 先折叠连续分隔符，再按整串裁剪首尾，避免 strings.Trim 把 sep 当成字符集误删内容。
	for strings.Contains(out, sep+sep) {
		out = strings.ReplaceAll(out, sep+sep, sep)
	}
	for strings.HasPrefix(out, sep) {
		out = strings.TrimPrefix(out, sep)
	}
	for strings.HasSuffix(out, sep) {
		out = strings.TrimSuffix(out, sep)
	}
	return out
}
