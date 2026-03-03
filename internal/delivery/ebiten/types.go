package ebiten

import (
	"my-live-novel/internal/usecase"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"golang.org/x/image/font"
)

const (
	StateMenu = iota // 0
	StateGame        // 1
	StateSetting
)

type GameHandler struct {
	StoryManager   *usecase.StoryManager
	ThaiFont       font.Face
	msgBox         *ebiten.Image
	settingOverlay *ebiten.Image
	MenuBG         *ebiten.Image
	GameBG         *ebiten.Image
	CharacterImg   *ebiten.Image
	BGM            *audio.Player
	SFX            *audio.Player

	GameState      int
	TextCounter    int // สำหรับ Typewriter
	LastDialogueID int // เพื่อเช็คว่าเปลี่ยนบรรทัดหรือยัง
}
