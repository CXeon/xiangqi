package app

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"

	"github.com/CXeon/xiangqi/assets"
	"github.com/CXeon/xiangqi/core"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type spriteAsset struct {
	img   *ebiten.Image
	alpha *image.Alpha
	w     int
	h     int
}

// HitTest 根据真实的逐像素 Alpha 通道判定局部坐标是否点中棋子非透明区域。
func (s *spriteAsset) HitTest(localX, localY int) bool {
	if s == nil || s.alpha == nil {
		return false
	}
	if localX < 0 || localX >= s.w || localY < 0 || localY >= s.h {
		return false
	}
	return s.alpha.AlphaAt(localX, localY).A > 0
}

// Assets 集中管理应用层图像与可复用的字体对象。
type Assets struct {
	board      *ebiten.Image
	pieces     map[core.Piece]*spriteAsset
	fontSmall  *text.GoTextFace
	fontMedium *text.GoTextFace
	fontLarge  *text.GoTextFace
}

func extractAlphaMask(img image.Image) *image.Alpha {
	bounds := img.Bounds()
	mask := image.NewAlpha(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// 正确读取原图像素颜色，提取真实 Alpha 通道
			mask.Set(x-bounds.Min.X, y-bounds.Min.Y, img.At(x, y))
		}
	}
	return mask
}

func loadSpriteAsset(data []byte) (*spriteAsset, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	return &spriteAsset{
		img:   ebiten.NewImageFromImage(img),
		alpha: extractAlphaMask(img),
		w:     b.Dx(),
		h:     b.Dy(),
	}, nil
}

// LoadAssets 显式加载全部内嵌静态资源并返回错误，避免在 init() 中 log.Fatal。
func LoadAssets() (*Assets, error) {
	boardImg, _, err := image.Decode(bytes.NewReader(assets.Board))
	if err != nil {
		return nil, fmt.Errorf("decode board image: %w", err)
	}

	pieceData := map[core.Piece][]byte{
		{Side: core.Black, Type: core.Chariot}:  assets.BlackJu,
		{Side: core.Black, Type: core.Horse}:    assets.BlackMa,
		{Side: core.Black, Type: core.Elephant}: assets.BlackXiang,
		{Side: core.Black, Type: core.Advisor}:  assets.BlackShi,
		{Side: core.Black, Type: core.General}:  assets.BlackJiang,
		{Side: core.Black, Type: core.Cannon}:   assets.BlackPao,
		{Side: core.Black, Type: core.Soldier}:  assets.BlackZu,

		{Side: core.Red, Type: core.Chariot}:  assets.RedJu,
		{Side: core.Red, Type: core.Horse}:    assets.RedMa,
		{Side: core.Red, Type: core.Elephant}: assets.RedXiang,
		{Side: core.Red, Type: core.Advisor}:  assets.RedShi,
		{Side: core.Red, Type: core.General}:  assets.RedShuai,
		{Side: core.Red, Type: core.Cannon}:   assets.RedPao,
		{Side: core.Red, Type: core.Soldier}:  assets.RedBing,
	}

	pieces := make(map[core.Piece]*spriteAsset, len(pieceData))
	for key, raw := range pieceData {
		asset, err := loadSpriteAsset(raw)
		if err != nil {
			return nil, fmt.Errorf("decode piece %s: %w", key.Name(), err)
		}
		pieces[key] = asset
	}

	faceSource, err := text.NewGoTextFaceSource(bytes.NewReader(assets.HanziTTF))
	if err != nil {
		return nil, fmt.Errorf("load font source: %w", err)
	}

	return &Assets{
		board:  ebiten.NewImageFromImage(boardImg),
		pieces: pieces,
		fontSmall: &text.GoTextFace{
			Source:    faceSource,
			Direction: text.DirectionLeftToRight,
			Size:      16,
		},
		fontMedium: &text.GoTextFace{
			Source:    faceSource,
			Direction: text.DirectionLeftToRight,
			Size:      20,
		},
		fontLarge: &text.GoTextFace{
			Source:    faceSource,
			Direction: text.DirectionLeftToRight,
			Size:      30,
		},
	}, nil
}
