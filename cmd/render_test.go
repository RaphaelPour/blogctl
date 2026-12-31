package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderPostFiles(t *testing.T) {
	post, out := t.TempDir(), t.TempDir()
	for _, name := range []string{"photo.png", "coverage-report.html", "private.txt"} {
		if err := os.WriteFile(filepath.Join(post, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	html, err := renderPostFiles([]byte("IMAGE(photo.png) ATTACHMENT(coverage-report.html)"), post, out, "test-post")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, `<img src="test-post_photo.png"/>`) ||
		!strings.Contains(html, `<a href="test-post_coverage-report.html" download>coverage-report.html</a>`) {
		t.Fatalf("unexpected post: %s", html)
	}
	for _, name := range []string{"photo.png", "coverage-report.html"} {
		data, err := os.ReadFile(filepath.Join(out, "test-post_"+name))
		if err != nil || string(data) != name {
			t.Fatalf("copied %q: %s (%v)", name, data, err)
		}
	}
	if _, err := renderPostFiles([]byte("ATTACHMENT(coverage-report.html)"), post, out, "other"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "other_coverage-report.html")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "test-post_private.txt")); !os.IsNotExist(err) {
		t.Fatal("copied unreferenced file")
	}
	const unsupported = "ATTACHMENT(sub/report.html) ATTACHMENT(.hidden)"
	if got, err := renderPostFiles([]byte(unsupported), post, out, "test-post"); err != nil || !strings.Contains(got, unsupported) {
		t.Fatalf("unsupported names should be left alone: %q (%v)", got, err)
	}
	examples := "`ATTACHMENT(inline.pdf)` [ATTACHMENT(link.pdf)](https://example.org) " +
		"<span title=\"ATTACHMENT(title.pdf)\">label</span>\n\n```\nATTACHMENT(code.pdf)\n```"
	got, err := renderPostFiles([]byte(examples), post, out, "test-post")
	if err != nil || strings.Contains(got, " download>") || !strings.Contains(got, "ATTACHMENT(inline.pdf)") {
		t.Fatalf("examples should be left alone: %q (%v)", got, err)
	}
	if _, err := renderPostFiles([]byte("ATTACHMENT(missing.pdf)"), post, out, "test-post"); err == nil {
		t.Fatal("expected missing attachment error")
	}
}
