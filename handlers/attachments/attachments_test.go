package attachments

import (
	"strings"
	"testing"
)

func FuzzSafeName(f *testing.F) {
	f.Add(`C:\Users\me\file.txt`)
	f.Add(`"evil\r\nContent-Disposition: inline`)
	f.Add("../../etc/passwd")
	f.Add("")

	f.Fuzz(func(t *testing.T, name string) {
		safe := safeName(name)
		if safe == "" {
			t.Fatal("safeName must never return an empty name")
		}
		if strings.ContainsAny(safe, "\"\\\r\n") {
			t.Fatalf("unsafe characters survived in %q", safe)
		}
		if strings.Contains(safe, "/") {
			t.Fatalf("path separator survived in %q", safe)
		}
	})
}
