package actions

import (
	"strings"
	"testing"
)

func FuzzExtractMentions(f *testing.F) {
	f.Add("@ana hola")
	f.Add("")
	f.Add("mail a@b.c y @@x")
	f.Add("@Team-Backend @luis.90_")

	f.Fuzz(func(t *testing.T, body string) {
		mentions := ExtractMentions(body)
		for handle := range mentions {
			if handle == "" {
				t.Fatal("mentions must not be empty")
			}
			if handle != strings.ToLower(handle) {
				t.Fatalf("mention %q is not lowercased", handle)
			}
		}
	})
}

func BenchmarkExtractMentions(b *testing.B) {
	body := "@ana @luis please check https://example.com @team-backend"

	for range b.N {
		ExtractMentions(body)
	}
}
