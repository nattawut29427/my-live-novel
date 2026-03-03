package infrastructure

import (
	"os"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3" // หรือ wav/vorbis
)

// สร้าง AudioContext เพียงครั้งเดียว (Singleton)
var AudioContext = audio.NewContext(44100)

func LoadSound(path string) (*audio.Player, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	// ถอดรหัสไฟล์ MP3
	d, err := mp3.DecodeWithSampleRate(44100, f)
	if err != nil {
		return nil, err
	}

	// สร้าง Player สำหรับควบคุมการเล่น (Play, Pause, Volume)
	return AudioContext.NewPlayer(d)
}