// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package matrix

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestBlocksHTMLCode(t *testing.T) {
	html := `<p>before</p><pre><code class="language-go">fmt.Println(&quot;hi&quot;)</code></pre><p>after</p>`
	parts := Blocks("", html)
	if len(parts) != 3 || parts[0].Text != "before" || !parts[1].Code || parts[1].Lang != "go" || parts[1].Text != `fmt.Println("hi")` || parts[2].Text != "after" {
		t.Fatalf("%+v", parts)
	}
	plain := `<pre class="hljs language-rust"><code>fn main() {}</code></pre>`
	parts = Blocks("ignored fences\n```go\nx\n```", plain)
	if len(parts) != 1 || parts[0].Lang != "rust" || parts[0].Text != "fn main() {}" {
		t.Fatalf("%+v", parts)
	}
}

func TestBlocksFence(t *testing.T) {
	body := "see\n```python\nprint(1)\n```\ndone"
	parts := Blocks(body, "")
	if len(parts) != 3 || parts[0].Text != "see" || !parts[1].Code || parts[1].Lang != "python" || parts[1].Text != "print(1)" || parts[2].Text != "done" {
		t.Fatalf("%+v", parts)
	}
	parts = Blocks("```\nplain\n```", "")
	if len(parts) != 1 || parts[0].Lang != "" || parts[0].Text != "plain" {
		t.Fatalf("%+v", parts)
	}
}

func TestLayoutCodeFrame(t *testing.T) {
	rows := Layout("Ada:", "```python\nprint(1)\n```", "", 20)
	if len(rows) != 4 {
		t.Fatalf("rows %q", rows)
	}
	if rows[0] != "Ada:" {
		t.Fatal(rows[0])
	}
	if !strings.HasPrefix(rows[1], "┌") || !strings.Contains(rows[1], " python ") || !strings.HasSuffix(rows[1], "┐") {
		t.Fatal(rows[1])
	}
	if lipgloss.Width(rows[1]) != 20 || lipgloss.Width(rows[2]) != 20 || lipgloss.Width(rows[3]) != 20 {
		t.Fatalf("width %q", rows[1:])
	}
	if !strings.Contains(rows[2], "print(1)") || !strings.HasPrefix(rows[2], "│") {
		t.Fatal(rows[2])
	}
	if !strings.HasPrefix(rows[3], "└") || !strings.HasSuffix(rows[3], "┘") {
		t.Fatal(rows[3])
	}
	bare := Layout("Ada:", "```\nplain\n```", "", 12)
	if strings.Contains(bare[1], "plain") || !strings.HasPrefix(bare[1], "┌─") {
		t.Fatalf("unnamed frame %q", bare)
	}
	prose := Layout("Ada:", "hello", "", 20)
	if len(prose) != 1 || prose[0] != "Ada: hello" {
		t.Fatal(prose)
	}
}
