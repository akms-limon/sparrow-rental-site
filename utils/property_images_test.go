package utils

import "testing"

func TestRandomPropertyImage(t *testing.T) {
	images := []string{"/static/a.jpg", "/static/b.jpg"}
	for i := 0; i < 100; i++ {
		got := RandomPropertyImage(images)
		if got != images[0] && got != images[1] {
			t.Fatalf("unexpected image %q", got)
		}
	}
	if RandomPropertyImage(nil) != "" {
		t.Fatal("expected empty image")
	}
}
