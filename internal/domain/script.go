package domain

type Dialogue struct {
	ID         int    `json:"id"`
	Character  string `json:"character"`
	Text       string `json:"text"`
	Image      string `json:"image"`      // ชื่อไฟล์ตัวละคร (เช่น "gopher_happy.png")
	Background string `json:"background"` // ชื่อไฟล์ฉากหลัง (เช่น "room_bg.png")
}

// Interface สำหรับดึงข้อมูล (ลดการยึดติดกับไฟล์)
type StoryRepository interface {
	GetNextDialogue(currentID int) (*Dialogue, error)
}
