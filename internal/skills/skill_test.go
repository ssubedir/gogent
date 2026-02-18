package skills

import (
	"testing"
)

func TestSkillMatches(t *testing.T) {
	tests := []struct {
		name     string
		skill    *Skill
		query    string
		expected bool
	}{
		{
			name: "match by trigger",
			skill: &Skill{
				Name:     "test-skill",
				Triggers: []string{"deploy", "release"},
			},
			query:    "please deploy the app",
			expected: true,
		},
		{
			name: "match by name",
			skill: &Skill{
				Name: "code-reviewer",
			},
			query:    "use the code-reviewer skill",
			expected: true,
		},
		{
			name: "match by description keyword",
			skill: &Skill{
				Name:        "helper",
				Description: "Helps with docker containers",
			},
			query:    "docker ps not working",
			expected: true,
		},
		{
			name: "no match",
			skill: &Skill{
				Name:        "unrelated",
				Description: "Handles email notifications",
				Triggers:    []string{"email", "mail"},
			},
			query:    "deploy the database",
			expected: false,
		},
		{
			name: "case insensitive match",
			skill: &Skill{
				Triggers: []string{"KUBERNETES"},
			},
			query:    "kubernetes pods",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.skill.Matches(tt.query)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestSkillSystemPrompt(t *testing.T) {
	skill := &Skill{
		Name:        "test-skill",
		Description: "A test skill for unit tests",
		Content:     "Do something specific here.",
	}

	prompt := skill.SystemPrompt()

	if prompt == "" {
		t.Error("expected non-empty prompt")
	}

	if !contains(prompt, "test-skill") {
		t.Error("expected prompt to contain skill name")
	}

	if !contains(prompt, "A test skill for unit tests") {
		t.Error("expected prompt to contain description")
	}

	if !contains(prompt, "Do something specific here") {
		t.Error("expected prompt to contain content")
	}
}

func TestExtractKeywords(t *testing.T) {
	tests := []struct {
		name             string
		text             string
		minKeywords      int
		shouldContain    []string
		shouldNotContain []string
	}{
		{
			name:          "extract keywords from description",
			text:          "This tool helps with kubernetes deployment and management",
			minKeywords:   2,
			shouldContain: []string{"kubernetes", "deployment", "management"},
		},
		{
			name:             "filter stop words",
			text:             "This is a tool for the deployment of containers",
			shouldNotContain: []string{"this", "is", "a", "for", "the", "of"},
			shouldContain:    []string{"tool", "deployment", "containers"},
		},
		{
			name:          "short words filtered",
			text:          "run the app now with docker",
			shouldContain: []string{"docker"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keywords := extractKeywords(tt.text)

			if tt.minKeywords > 0 && len(keywords) < tt.minKeywords {
				t.Errorf("expected at least %d keywords, got %d", tt.minKeywords, len(keywords))
			}

			for _, kw := range tt.shouldContain {
				found := false
				for _, k := range keywords {
					if k == kw {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected keyword %q to be extracted", kw)
				}
			}

			for _, kw := range tt.shouldNotContain {
				for _, k := range keywords {
					if k == kw {
						t.Errorf("keyword %q should have been filtered", kw)
					}
				}
			}
		})
	}
}

func TestExtractKeywordsLimit(t *testing.T) {
	text := "alpha beta gamma delta epsilon zitemap eta theta iota kappa lambda mu nu"
	keywords := extractKeywords(text)

	if len(keywords) > 10 {
		t.Errorf("expected at most 10 keywords, got %d", len(keywords))
	}
}
