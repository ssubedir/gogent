package skills

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		path           string
		expectName     string
		expectDesc     string
		expectTriggers int
	}{
		{
			name:       "no frontmatter",
			input:      "This is the skill content.",
			path:       "/skills/my-skill/SKILL.md",
			expectName: "my-skill",
		},
		{
			name: "with frontmatter",
			input: `---
name: test-skill
description: A test skill
triggers:
  - test
  - demo
---
This is the content.`,
			path:           "/skills/test/SKILL.md",
			expectName:     "test-skill",
			expectDesc:     "A test skill",
			expectTriggers: 2,
		},
		{
			name: "partial frontmatter",
			input: `---
name: partial
---
Just content here.`,
			path:       "/skills/partial/SKILL.md",
			expectName: "partial",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skill, err := Parse([]byte(tt.input), tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if skill.Name != tt.expectName {
				t.Errorf("expected name %q, got %q", tt.expectName, skill.Name)
			}

			if skill.Description != tt.expectDesc {
				t.Errorf("expected description %q, got %q", tt.expectDesc, skill.Description)
			}

			if len(skill.Triggers) != tt.expectTriggers {
				t.Errorf("expected %d triggers, got %d", tt.expectTriggers, len(skill.Triggers))
			}
		})
	}
}

func TestParseInvalidYAML(t *testing.T) {
	input := `---
name: [invalid yaml structure
---
Content`

	_, err := Parse([]byte(input), "/test/SKILL.md")
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestFormatFrontmatter(t *testing.T) {
	skill := &Skill{
		Name:        "format-test",
		Description: "Testing format",
		Triggers:    []string{"trigger1", "trigger2"},
	}

	output := FormatFrontmatter(skill)

	if output == "" {
		t.Error("expected non-empty output")
	}

	if !contains(output, "name: format-test") {
		t.Error("expected output to contain name")
	}

	if !contains(output, "description: Testing format") {
		t.Error("expected output to contain description")
	}

	if !contains(output, "triggers:") {
		t.Error("expected output to contain triggers")
	}
}

func TestFormatFrontmatterNoTriggers(t *testing.T) {
	skill := &Skill{
		Name:        "no-triggers",
		Description: "No triggers here",
	}

	output := FormatFrontmatter(skill)

	if contains(output, "triggers:") {
		t.Error("expected output not to contain triggers section")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
