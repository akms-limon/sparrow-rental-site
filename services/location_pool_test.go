package services

import "testing"

func TestSlugPoolCycles(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		slug := slugForIndex(i)
		if slug == "" {
			t.Fatal("empty slug")
		}
		if i < len(locationPool) && seen[slug] {
			t.Fatalf("duplicate slug %s", slug)
		}
		seen[slug] = true
		if slug != slugForIndex(i%len(locationPool)) {
			t.Fatal("pool did not cycle")
		}
	}
}
