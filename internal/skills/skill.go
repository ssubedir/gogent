package skills

import (
	"fmt"
	"strings"
)

type Skill struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Triggers    []string `yaml:"triggers"`
	Content     string   `yaml:"-"`
	Path        string   `yaml:"-"`
}

func (s *Skill) Matches(query string) bool {
	queryLower := strings.ToLower(query)

	for _, trigger := range s.Triggers {
		if strings.Contains(queryLower, strings.ToLower(trigger)) {
			return true
		}
	}

	if strings.Contains(queryLower, strings.ToLower(s.Name)) {
		return true
	}

	descLower := strings.ToLower(s.Description)
	keywords := extractKeywords(descLower)
	for _, kw := range keywords {
		if strings.Contains(queryLower, kw) {
			return true
		}
	}

	return false
}

func (s *Skill) SystemPrompt() string {
	return fmt.Sprintf(`
## Skill: %s

%s

%s
`, s.Name, s.Description, s.Content)
}

func extractKeywords(text string) []string {
	stopWords := map[string]bool{
		"a": true, "an": true, "the": true, "and": true, "or": true,
		"to": true, "for": true, "of": true, "in": true, "on": true,
		"with": true, "is": true, "are": true, "when": true, "use": true,
		"this": true, "that": true, "it": true, "be": true, "by": true,
	}

	words := strings.Fields(text)
	var keywords []string
	for _, word := range words {
		word = strings.Trim(word, ".,!?;:\"'()")
		if len(word) > 3 && !stopWords[word] {
			keywords = append(keywords, word)
		}
	}

	if len(keywords) > 10 {
		keywords = keywords[:10]
	}

	return keywords
}
