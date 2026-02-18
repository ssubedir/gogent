package skills

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const SkillFileName = "SKILL.md"

func ParseFile(path string) (*Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read skill file: %w", err)
	}

	return Parse(data, path)
}

func Parse(data []byte, path string) (*Skill, error) {
	content := string(data)

	var frontmatter string
	var body string

	if strings.HasPrefix(content, "---") {
		parts := strings.SplitN(content, "---", 3)
		if len(parts) >= 3 {
			frontmatter = parts[1]
			body = strings.TrimSpace(parts[2])
		}
	} else {
		body = content
	}

	skill := &Skill{
		Content: body,
		Path:    path,
	}

	if frontmatter != "" {
		if err := yaml.Unmarshal([]byte(frontmatter), skill); err != nil {
			return nil, fmt.Errorf("failed to parse YAML frontmatter: %w", err)
		}
	}

	if skill.Name == "" {
		dir := filepath.Dir(path)
		skill.Name = filepath.Base(dir)
	}

	return skill, nil
}

func ParseDir(dir string) ([]*Skill, error) {
	var skills []*Skill

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read skills directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillPath := filepath.Join(dir, entry.Name(), SkillFileName)
		if _, err := os.Stat(skillPath); os.IsNotExist(err) {
			continue
		}

		skill, err := ParseFile(skillPath)
		if err != nil {
			return nil, fmt.Errorf("failed to parse skill %s: %w", entry.Name(), err)
		}

		skills = append(skills, skill)
	}

	return skills, nil
}

func FormatFrontmatter(skill *Skill) string {
	var buf bytes.Buffer
	buf.WriteString("---\n")
	buf.WriteString(fmt.Sprintf("name: %s\n", skill.Name))
	buf.WriteString(fmt.Sprintf("description: %s\n", skill.Description))
	if len(skill.Triggers) > 0 {
		buf.WriteString("triggers:\n")
		for _, t := range skill.Triggers {
			buf.WriteString(fmt.Sprintf("  - %s\n", t))
		}
	}
	buf.WriteString("---\n")
	return buf.String()
}
