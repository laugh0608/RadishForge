package projects

import (
	"encoding/json"
	"testing"
)

func TestMilestoneTarget(t *testing.T) {
	for _, test := range []struct {
		raw  string
		want int64
		ok   bool
	}{
		{"null", 0, true}, {`"9007199254740993"`, 9007199254740993, true},
		{"", 0, false}, {"0", 0, false}, {`"0"`, 0, false}, {`""`, 0, false}, {`"01"`, 0, false},
		{"12", 0, false}, {"1.5", 0, false}, {`"9223372036854775808"`, 0, false},
		{`"-2"`, 0, false}, {`"null"`, 0, false}, {"false", 0, false}, {"{}", 0, false},
	} {
		if got, ok := milestoneTarget(json.RawMessage(test.raw)); got != test.want || ok != test.ok {
			t.Errorf("target %q got %d, %v", test.raw, got, ok)
		}
	}
}
