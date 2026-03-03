package infrastructure

import (
	"encoding/json"
	"os"
	"my-live-novel/internal/domain"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

func LoadScript(path string) ([]domain.Dialogue, error) {
	file, err := os.ReadFile(path)
	if err != nil { return nil, err }
	var s []domain.Dialogue
	return s, json.Unmarshal(file, &s)
}

func LoadFont(path string, size float64) (font.Face, error) {
	b, err := os.ReadFile(path)
	if err != nil { return nil, err }
	f, err := truetype.Parse(b)
	if err != nil { return nil, err }
	return truetype.NewFace(f, &truetype.Options{
		Size: size, DPI: 72, Hinting: font.HintingFull,
	}), nil
}