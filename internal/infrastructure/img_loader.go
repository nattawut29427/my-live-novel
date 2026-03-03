package infrastructure

import (
    "image"
    _ "image/png"  // อย่าลืม import สองตัวนี้เพื่อให้อ่านไฟล์ภาพได้
    _ "image/jpeg"
    "os"
    "github.com/hajimehoshi/ebiten/v2"
)

func LoadImage(path string) (*ebiten.Image, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    img, _, err := image.Decode(f)
    if err != nil {
        return nil, err
    }

    return ebiten.NewImageFromImage(img), nil
}