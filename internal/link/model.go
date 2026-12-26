package link

import (
	"go/adv-demo/internal/stat"
	"math/rand/v2"

	"gorm.io/gorm"
)

// alphabet содержит допустимые символы для генерации хеша.
const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

type Link struct {
	gorm.Model
	Url   string      `json:"url"`
	Hash  string      `json:"hash" gorm:"uniqueIndex"`
	Stats []stat.Stat `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

func NewLink(url string) *Link {
	return &Link{
		Url:  url,
		Hash: RandHash(7),
	}
}

func RandHash(n int) string {
	if n <= 0 {
		return ""
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[rand.IntN(len(alphabet))]
	}
	return string(b)
}

func (link *Link) GenerateHash() {
	link.Hash = RandHash(7)
}
