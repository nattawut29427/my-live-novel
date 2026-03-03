package ebiten

import (
	"image/color"
	"my-live-novel/internal/domain"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
)

func (h *GameHandler) drawGame(screen *ebiten.Image) {
	d := h.StoryManager.GetCurrent()

	//  Background
	if h.GameBG != nil {
		op := &ebiten.DrawImageOptions{}
		imgW, imgH := h.GameBG.Bounds().Dx(), h.GameBG.Bounds().Dy()
		op.GeoM.Scale(float64(domain.ScreenWidth)/float64(imgW), float64(domain.ScreenHeight)/float64(imgH))
		screen.DrawImage(h.GameBG, op)
	}

	// Character Sprite 
	if h.CharacterImg != nil {
		op := &ebiten.DrawImageOptions{}
		charW := h.CharacterImg.Bounds().Dx()
		charH := h.CharacterImg.Bounds().Dy()

		scale := 2.0
		if charH > 600 { 
			scale = 600.0 / float64(charH)
		}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(domain.ScreenWidth)-float64(charW)*scale, float64(domain.ScreenHeight)-float64(charH)*scale-100)
		screen.DrawImage(h.CharacterImg, op)
	}

	// วาดกล่องข้อความ
	op := &ebiten.DrawImageOptions{}
	boxY := float64(domain.ScreenHeight - 250)
	op.GeoM.Translate(20, boxY)
	screen.DrawImage(h.msgBox, op)

	// วาดชื่อตัวละคร
	text.Draw(screen, d.Character, h.ThaiFont, 60, int(boxY)-20, color.RGBA{255, 200, 0, 255})

	// วาดบทพูด 
	fullText := []rune(d.Text)
	if h.TextCounter > len(fullText) {
		h.TextCounter = len(fullText)
	}
	displayText := string(fullText[:h.TextCounter])
	text.Draw(screen, displayText, h.ThaiFont, 60, int(boxY)+60, color.White)

	// ปุ่ม ESC บอกใบ้
	text.Draw(screen, "[ESC] Settings", h.ThaiFont, domain.ScreenWidth-200, 50, color.RGBA{150, 150, 150, 255})
}
