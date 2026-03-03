package ebiten

import (
	"image/color"
	"my-live-novel/internal/domain"
	"my-live-novel/internal/infrastructure"
	"my-live-novel/internal/usecase"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/font"
)

func NewGameHandler(sm *usecase.StoryManager, f font.Face) *GameHandler {
	// สร้างกล่องข้อความเตรียมไว้ครั้งเดียว
	msgBox := ebiten.NewImage(domain.ScreenWidth-40, 200)
	msgBox.Fill(color.RGBA{0, 0, 0, 180})

	// สร้างพื้นหลังตอน Setting
	overlay := ebiten.NewImage(domain.ScreenWidth, domain.ScreenHeight)
	overlay.Fill(color.RGBA{0, 0, 0, 150})

	return &GameHandler{
		StoryManager:   sm,
		ThaiFont:       f,
		msgBox:         msgBox,
		settingOverlay: overlay,
	}
}

func (h *GameHandler) Update() error {
	if h.BGM != nil && !h.BGM.IsPlaying() {
		h.BGM.Play()
	}

	switch h.GameState {
	case StateMenu:
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || ebiten.IsKeyPressed(ebiten.KeySpace) {
			h.GameState = StateGame
		}
	case StateGame:
		d := h.StoryManager.GetCurrent()

		// 1. ถ้าเปลี่ยนบรรทัด ให้ Reset ตัวนับ Typewriter และโหลดรูปใหม่
		if d.ID != h.LastDialogueID {
			h.TextCounter = 0
			h.LastDialogueID = d.ID
			if d.Background != "" {
				bg, _ := infrastructure.LoadImage(d.Background)
				h.GameBG = bg
			}
			if d.Image != "" {
				char, _ := infrastructure.LoadImage(d.Image)
				h.CharacterImg = char
			} else {
				h.CharacterImg = nil
			}
		}

		// 2. เพิ่มตัวนับ Typewriter
		fullTextRune := []rune(d.Text)
		if h.TextCounter < len(fullTextRune) {
			h.TextCounter++
		}

		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			// ถ้ายังพิมพ์ไม่เสร็จ ให้กดเพื่อข้ามเนื้อความ
			if h.TextCounter < len(fullTextRune) {
				h.TextCounter = len(fullTextRune)
			} else {
				h.StoryManager.Next()
			}
		} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			h.GameState = StateSetting
		}

	case StateSetting:
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || ebiten.IsKeyPressed(ebiten.KeySpace) {
			h.GameState = StateGame
		}
	}
	return nil
}

func (h *GameHandler) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 20, 255})

	switch h.GameState {
	case StateMenu:
		h.drawMenu(screen)
	case StateGame:
		h.drawGame(screen)
	case StateSetting:
		h.drawSetting(screen)
	}
}

func (h *GameHandler) Layout(w, h_in int) (int, int) {
	return domain.ScreenWidth, domain.ScreenHeight
}
