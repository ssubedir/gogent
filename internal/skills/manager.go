package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Manager struct {
	mu       sync.RWMutex
	skills   map[string]*Skill
	skillDir string
}

func NewManager() *Manager {
	return &Manager{
		skills: make(map[string]*Skill),
	}
}

func (m *Manager) AddSkillDir(dir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.skillDir = dir

	skills, err := ParseDir(dir)
	if err != nil {
		return fmt.Errorf("failed to parse skills from %s: %w", dir, err)
	}

	for _, skill := range skills {
		m.skills[skill.Name] = skill
	}

	return nil
}

func (m *Manager) AddSkill(skill *Skill) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.skills[skill.Name] = skill
}

func (m *Manager) Get(name string) (*Skill, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	skill, ok := m.skills[name]
	return skill, ok
}

func (m *Manager) All() []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	skills := make([]*Skill, 0, len(m.skills))
	for _, s := range m.skills {
		skills = append(skills, s)
	}
	return skills
}

func (m *Manager) Match(query string) []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var matched []*Skill
	for _, skill := range m.skills {
		if skill.Matches(query) {
			matched = append(matched, skill)
		}
	}
	return matched
}

func (m *Manager) Refresh() error {
	if m.skillDir == "" {
		return nil
	}
	return m.AddSkillDir(m.skillDir)
}

func DefaultSkillsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".gogent", "skills")
}
