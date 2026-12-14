package textutil

import "testing"

func TestWidth(t *testing.T) {
	if got := Width("hello"); got != 5 {
		t.Fatalf("got %d", got)
	}
	if got := Width("你好"); got != 4 {
		t.Fatalf("got %d", got)
	}
}

func TestWrapChar(t *testing.T) {
	lines := Wrap("你好世界", 4, WrapChar)
	want := []string{"你好", "世界"}
	if len(lines) != len(want) {
		t.Fatalf("got %#v", lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("got %#v", lines)
		}
	}
}

func TestWrapWord(t *testing.T) {
	lines := Wrap("hello world foo", 7, WrapWord)
	want := []string{"hello", "world", "foo"}
	if len(lines) != len(want) {
		t.Fatalf("got %#v", lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("got %#v", lines)
		}
	}
}

func TestWrapEmpty(t *testing.T) {
	lines := Wrap("", 10, WrapWord)
	if len(lines) != 1 || lines[0] != "" {
		t.Fatalf("got %#v", lines)
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("你好世界", 5, "…"); got != "你好…" {
		t.Fatalf("got %q", got)
	}
	if got := Truncate("abc", 5, "…"); got != "abc" {
		t.Fatalf("got %q", got)
	}
}
