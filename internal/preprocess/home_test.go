package preprocess

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestHomePreservesOtherContent(t *testing.T) {
	before := "<!--keep--><DIV class='x' id='tiles'><div>old</div></DIV>\n<script>let x = '{{keep}}';</script><p>&nbsp; &amp;</p>"
	input := map[string]any{"head": map[string]any{"title": "New title"}, "body": map[string]any{"content": before, "extra": true}, "tiles_component": []any{map[string]any{"tiles_block_id": "tiles", "tiles_component_type": "property"}}, "unknown": 42.0}
	raw, _ := json.Marshal(input)
	got, err := Home(raw)
	if err != nil {
		t.Fatal(err)
	}
	var actual map[string]any
	if err := json.Unmarshal(got, &actual); err != nil {
		t.Fatal(err)
	}
	input["body"].(map[string]any)["content"] = "<!--keep--><DIV class='x' id='tiles'>" + Placeholder("tiles") + "</DIV>\n<script>let x = '{{keep}}';</script><p>&nbsp; &amp;</p>"
	expectedRaw, _ := json.Marshal(input)
	var expected map[string]any
	json.Unmarshal(expectedRaw, &expected)
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected output: %s", got)
	}
}
