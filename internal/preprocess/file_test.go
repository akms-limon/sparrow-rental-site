package preprocess

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareFileRefreshAndPreserve(t *testing.T) {
	output := filepath.Join(t.TempDir(), "home.json")
	for _, label := range []string{"first", "second"} {
		raw := `{"body":{"content":"<div id=\"tiles\">old card</div><p>` + label + `</p>"},"tiles_component":[{"tiles_block_id":"tiles","tiles_component_type":"property"}],"extra":"keep"}`
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(raw)) }))
		err := PrepareFile(srv.Client(), srv.URL, "", output)
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(got), label) || !strings.Contains(string(got), "property-tiles") || !strings.Contains(string(got), "keep") || strings.Contains(string(got), "old card") {
			t.Fatalf("unexpected prepared JSON: %s", got)
		}
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte("invalid JSON"))
		}))
		err := PrepareFile(srv.Client(), srv.URL, "", output)
		srv.Close()
		if err == nil {
			t.Fatal("expected refresh failure")
		}
		after, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if string(before) != string(after) {
			t.Fatal("previous file changed after failed refresh")
		}
	}
}
