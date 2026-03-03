package ebiten

import (
	"image/color"
	"my-live-novel/internal/domain"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
)

func (h *GameHandler) drawMenu(screen *ebiten.Image) {
	if h.MenuBG == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	imgW := h.MenuBG.Bounds().Dx()
	imgH := h.MenuBG.Bounds().Dy()

	scaleX := float64(domain.ScreenWidth) / float64(imgW)
	scaleY := float64(domain.ScreenHeight) / float64(imgH)
	op.GeoM.Scale(scaleX, scaleY)

	screen.DrawImage(h.MenuBG, op)

	// จัดให้อยู่กึ่งกลางจอ
	text.Draw(screen, "MY LIVE NOVEL", h.ThaiFont, domain.ScreenWidth/2-150, domain.ScreenHeight/2-50, color.RGBA{255, 255, 0, 255})
	text.Draw(screen, "คลิกเพื่อเริ่มเกม", h.ThaiFont, domain.ScreenWidth/2-120, domain.ScreenHeight/2+50, color.White)
}
