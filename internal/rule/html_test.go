package rule_test

import (
	"testing"

	"legado-nsgo/internal/rule"
)

func TestHTMLToText(t *testing.T) {
	cases := []struct{ in, want string }{
		{"<p>雪停了。</p><p>院子里积了雪。</p>", "雪停了。\n院子里积了雪。"},
		{"第一行<br>第二行", "第一行\n第二行"},
		{"&lt;p&gt;转义过的&lt;/p&gt;&lt;p&gt;两段&lt;/p&gt;", "转义过的\n两段"},
		{"纯文本,没有标签", "纯文本,没有标签"},
		{"<div>甲&nbsp;乙</div>", "甲 乙"},
	}
	for _, c := range cases {
		if got := rule.HTMLToText(c.in); got != c.want {
			t.Errorf("HTMLToText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
