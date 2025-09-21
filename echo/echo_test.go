package echo

import "testing"

func TestEcho(t *testing.T) {
	expected := "hello world\n"
	got := Echo([]string{"hello", "world"})
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestEchoNoNewline(t *testing.T) {
	expected := "no newline"
	got := Echo([]string{"-n", "no", "newline"})
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestEchoEscape(t *testing.T) {
	expected := "no\nnewline"
	got := Echo([]string{"-n", "no\\nnewline"})
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}
