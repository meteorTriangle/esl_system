package enums

// ColorMode 電子紙色彩模式，字串型別便於 JSON 序列化與資料庫儲存
type ColorMode string

const (
	ColorModeBW   ColorMode = "BW"   // 黑白雙色
	ColorModeBWR  ColorMode = "BWR"  // 黑白紅三色
	ColorModeBWYR ColorMode = "BWYR" // 黑白黃紅四色
)

func (c ColorMode) IsValid() bool {
	switch c {
	case ColorModeBW, ColorModeBWR, ColorModeBWYR:
		return true
	}
	return false
}

// BitsPerPixel 回傳該色彩模式所需的位元深度，供 ESL 二進位編碼器使用
func (c ColorMode) BitsPerPixel() int {
	switch c {
	case ColorModeBW:
		return 1
	case ColorModeBWR, ColorModeBWYR:
		return 2
	}
	return 1
}

func (c ColorMode) String() string { return string(c) }
