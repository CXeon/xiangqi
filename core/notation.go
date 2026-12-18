package core

var redDigits = [10]string{"", "一", "二", "三", "四", "五", "六", "七", "八", "九"}
var blackDigits = [10]string{"", "１", "２", "３", "４", "５", "６", "７", "８", "９"}

func formatNum(side Side, n int) string {
	if n < 1 || n > 9 {
		return ""
	}
	if side == Red {
		return redDigits[n]
	}
	return blackDigits[n]
}

// fileIndex 返回从 side 视角看（红从右到左 1..9，黑从左到右 1..9）的纵线编号。
func fileIndex(side Side, x int) int {
	if side == Red {
		return BoardCols - x
	}
	return x + 1
}

// FormatChineseNotation 将落子前的盘面 b 与走法 m 格式化为标准中文纵线记谱（如“炮二平五”“马８进７”）。
func FormatChineseNotation(b *Board, m Move) string {
	p := b.At(m.From)
	if p.IsEmpty() {
		return m.UCCI()
	}

	prefix := formatPiecePrefix(b, p, m.From)

	dy := (m.To.Y - m.From.Y) * forwardDir(p.Side)
	var action string
	var dest string

	switch {
	case dy == 0:
		action = "平"
		dest = formatNum(p.Side, fileIndex(p.Side, m.To.X))
	case dy > 0:
		action = "进"
		if isDiagonalPiece(p.Type) {
			dest = formatNum(p.Side, fileIndex(p.Side, m.To.X))
		} else {
			dest = formatNum(p.Side, dy)
		}
	default:
		action = "退"
		if isDiagonalPiece(p.Type) {
			dest = formatNum(p.Side, fileIndex(p.Side, m.To.X))
		} else {
			dest = formatNum(p.Side, -dy)
		}
	}

	return prefix + action + dest
}

func isDiagonalPiece(t PieceType) bool {
	return t == Horse || t == Advisor || t == Elephant
}

// formatPiecePrefix 生成前两个字符（如“炮二”“前车”“中兵”）。
func formatPiecePrefix(b *Board, p Piece, from Coord) string {
	// 统计同纵线上所有同类己方棋子，并按前进方向从前到后排序
	var sameFileYs []int
	if p.Side == Red {
		for y := BoardRows - 1; y >= 0; y-- {
			if b[y][from.X] == p {
				sameFileYs = append(sameFileYs, y)
			}
		}
	} else {
		for y := 0; y < BoardRows; y++ {
			if b[y][from.X] == p {
				sameFileYs = append(sameFileYs, y)
			}
		}
	}

	// 仕/士、相/象通常即使同列也直接报纵线号（或常规纵线），当只有 1 子时直接“子名+纵线”
	if len(sameFileYs) <= 1 || p.Type == Advisor || p.Type == Elephant || p.Type == General {
		return p.Name() + formatNum(p.Side, fileIndex(p.Side, from.X))
	}

	rank := 0
	for i, y := range sameFileYs {
		if y == from.Y {
			rank = i
			break
		}
	}

	// 若是兵/卒且全盘有多条纵线存在复数兵/卒，可用位置字+纵线号消歧
	if p.Type == Soldier && hasOtherMultiSoldierFile(b, p, from.X) {
		posChar := positionLabel(len(sameFileYs), rank)
		return posChar + formatNum(p.Side, fileIndex(p.Side, from.X))
	}

	return positionLabel(len(sameFileYs), rank) + p.Name()
}

func hasOtherMultiSoldierFile(b *Board, p Piece, excludeX int) bool {
	for x := 0; x < BoardCols; x++ {
		if x == excludeX {
			continue
		}
		cnt := 0
		for y := 0; y < BoardRows; y++ {
			if b[y][x] == p {
				cnt++
			}
		}
		if cnt >= 2 {
			return true
		}
	}
	return false
}

func positionLabel(total, rankFromFront int) string {
	switch total {
	case 2:
		if rankFromFront == 0 {
			return "前"
		}
		return "后"
	case 3:
		switch rankFromFront {
		case 0:
			return "前"
		case 1:
			return "中"
		default:
			return "后"
		}
	default:
		if rankFromFront >= 0 && rankFromFront < 5 {
			return redDigits[rankFromFront+1]
		}
		return "后"
	}
}
