package searchtext

import "testing"

func TestSegmentSplitsCJK(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"变量的作用", "变 量 的 作 用"},
		{"Vue3组件入门", "Vue3 组 件 入 门"},
		{"JavaScript 中 使用 let", "JavaScript 中 使 用 let"},
		{"  ", ""},
	}
	for _, c := range cases {
		if got := Segment(c.in); got != c.want {
			t.Errorf("Segment(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBuildMatchQuery(t *testing.T) {
	cases := []struct {
		q, want string
	}{
		{"变量", `"变 量"`},
		{"vue", `"vue"*`},
		{"Vue3 组件", `"vue3"* "组 件"`},
		{"c++ 入门", `"c"* "入 门"`},
		{"   ", ""},
		{"!!!", ""},
	}
	for _, c := range cases {
		if got := BuildMatchQuery(c.q); got != c.want {
			t.Errorf("BuildMatchQuery(%q) = %q, want %q", c.q, got, c.want)
		}
	}
}

func TestHighlight(t *testing.T) {
	got := Highlight("JavaScript 中声明变量 <b>", "变量")
	want := `JavaScript 中声明<mark class="search-mark">变量</mark> &lt;b&gt;`
	if got != want {
		t.Errorf("Highlight = %q, want %q", got, want)
	}
	got = Highlight("Vue3 组件化开发", "vue")
	if want := `<mark class="search-mark">Vue</mark>3 组件化开发`; got != want {
		t.Errorf("Highlight ascii = %q, want %q", got, want)
	}
	if got := Highlight("普通文本", ""); got != "普通文本" {
		t.Errorf("Highlight empty query = %q", got)
	}
}
