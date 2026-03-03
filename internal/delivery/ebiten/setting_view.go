package ebiten

import (
	"image/color"
	"my-live-novel/internal/domain"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
)

func (h *GameHandler) drawSetting(screen *ebiten.Image) {
	// ใช้ overlay ที่สร้างไว้ล่วงหน้าเพื่อ Performance
	screen.DrawImage(h.settingOverlay, nil)

	centerX := domain.ScreenWidth / 2
	text.Draw(screen, "SETTINGS", h.ThaiFont, centerX-100, 300, color.RGBA{255, 255, 0, 255})

	text.Draw(screen, "1. กลับไปที่เกม (คลิก)", h.ThaiFont, centerX-150, 450, color.White)
	text.Draw(screen, "2. ออกจากเกม (Alt+F4)", h.ThaiFont, centerX-150, 520, color.White)
}
