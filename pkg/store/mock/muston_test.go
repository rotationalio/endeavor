package mock

import (
	"strings"
	"testing"
)

func TestMustOnNilFunc(t *testing.T) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		if s, ok := r.(string); !ok || !strings.HasSuffix(s, " not implemented") {
			t.Fatalf("unexpected panic: %#v", r)
		}
	}()
	var f func()
	mustOn("OnX", f)
}
