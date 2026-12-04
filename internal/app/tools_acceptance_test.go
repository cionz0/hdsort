package app_test

import "testing"

import "github.com/cionz0/hdsort/internal/app"

func TestAcceptance_ReviewShowsOneTool(t *testing.T) {
	tools := app.ReviewTools()
	want := []struct {
		name      string
		directory bool
	}{
		{name: "Duplicates"},
		{name: "Similar"},
		{name: "Make space", directory: true},
		{name: "Empty", directory: true},
		{name: "Temporary", directory: true},
		{name: "Does not open", directory: true},
		{name: "Arrange by type", directory: true},
	}
	if len(tools) != len(want) {
		t.Fatalf("tools = %d", len(tools))
	}
	seen := map[string]bool{}
	for i, tool := range tools {
		if tool.Name != want[i].name || tool.Directory != want[i].directory {
			t.Fatalf("tool %d = %+v", i, tool)
		}
		if seen[tool.Name] {
			t.Fatalf("duplicate tool %s", tool.Name)
		}
		seen[tool.Name] = true
	}
}
