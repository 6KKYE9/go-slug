package main

import "testing"

func TestSlugifyBasic(t *testing.T) {
	got := slugify("Hello, World!", "-", true)
	want := "hello-world"
	if got != want {
		t.Errorf("slugify(%q) = %q, want %q", "Hello, World!", got, want)
	}
}

func TestSlugifyChinese(t *testing.T) {
	// 中文逐字保留，英文转小写，标点当分隔。
	got := slugify("Hello, 世界！Go 编程", "-", true)
	want := "hello-世界-go-编程"
	if got != want {
		t.Errorf("slugify 中文 = %q, want %q", got, want)
	}
}

func TestSlugifyCustomSep(t *testing.T) {
	got := slugify("My First Post", "_", true)
	want := "my_first_post"
	if got != want {
		t.Errorf("slugify 自定义分隔符 = %q, want %q", got, want)
	}
}

func TestSlugifyKeepCase(t *testing.T) {
	got := slugify("Keep Case", "-", false)
	want := "Keep-Case"
	if got != want {
		t.Errorf("slugify 保留大小写 = %q, want %q", got, want)
	}
}

func TestSlugifyLeadingTrailingPunct(t *testing.T) {
	// 开头结尾的标点应被当分隔并裁掉，不留首尾分隔符。
	got := slugify("!!!  Hello World  ???", "-", true)
	want := "hello-world"
	if got != want {
		t.Errorf("slugify 首尾标点 = %q, want %q", got, want)
	}
}

func TestSlugifyCollapseSeparators(t *testing.T) {
	// 多个连续分隔符应折叠成一个。
	got := slugify("a   b --- c", "-", true)
	want := "a-b-c"
	if got != want {
		t.Errorf("slugify 折叠分隔符 = %q, want %q", got, want)
	}
}

func TestSlugifyMultiCharSep(t *testing.T) {
	// 多字符分隔符也应被正确折叠和裁剪（验证不用 strings.Trim 的字符集陷阱）。
	got := slugify("  foo .. bar  ", "..", true)
	want := "foo..bar"
	if got != want {
		t.Errorf("slugify 多字符分隔符 = %q, want %q", got, want)
	}
}

func TestSlugifyOnlyPunct(t *testing.T) {
	// 全是标点时不应输出任何分隔符。
	got := slugify("!!!???", "-", true)
	want := ""
	if got != want {
		t.Errorf("slugify 纯标点 = %q, want %q", got, want)
	}
}
