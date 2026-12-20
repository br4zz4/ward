package secrets

import "testing"

func TestTreeLeaf(t *testing.T) {
	root := func() *Tree {
		return NewTree(map[string]interface{}{
			"app": map[string]interface{}{
				"main": map[string]interface{}{
					"token": "abc",
					"port":  8080,
					"flag":  true,
					"db": map[string]interface{}{
						"pass": "deep",
					},
				},
			},
		})
	}
	cases := []struct {
		name   string
		path   string
		want   string
		wantOK bool
	}{
		{"string leaf", "app.main.token", "abc", true},
		{"numeric leaf via Sprint", "app.main.port", "8080", true},
		{"bool leaf via Sprint", "app.main.flag", "true", true},
		{"group is not a leaf", "app.main.db", "", false},
		{"root group is not a leaf", "app", "", false},
		{"missing leaf", "app.main.missing", "", false},
		{"missing branch", "nope.main.token", "", false},
		{"nested path", "app.main.db.pass", "deep", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			tr := root()

			// act
			got, ok := tr.Leaf(tc.path)

			// assert
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("Leaf(%q) = (%q, %v), want (%q, %v)", tc.path, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}
