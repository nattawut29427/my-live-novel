package usecase

import "my-live-novel/internal/domain"

type StoryManager struct {
    scripts []domain.Dialogue
    index   int
}

func NewStoryManager(scripts []domain.Dialogue) *StoryManager {
    return &StoryManager{scripts: scripts, index: 0}
}

// Next คือ Logic การข้ามบทสนทนา
func (m *StoryManager) Next() {
    if m.index < len(m.scripts)-1 {
        m.index++
    }
}

// GetCurrent รับข้อมูลบทปัจจุบัน
func (m *StoryManager) GetCurrent() domain.Dialogue {
    return m.scripts[m.index]
}

// IsEnd เช็คว่าจบเกมหรือยัง
func (m *StoryManager) IsEnd() bool {
    return m.index >= len(m.scripts)-1
}