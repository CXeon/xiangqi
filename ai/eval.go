package ai

import "github.com/CXeon/xiangqi/core"

const (
	scoreGeneral  = 10000
	scoreChariot  = 900
	scoreCannon   = 450
	scoreHorse    = 400
	scoreAdvisor  = 200
	scoreElephant = 200
	scoreSoldier  = 100
)

// PieceValue 返回单颗棋子的基础子力分值（用于局面评估与 MVV-LVA 吃子排序）。
func PieceValue(t core.PieceType) int {
	switch t {
	case core.General:
		return scoreGeneral
	case core.Chariot:
		return scoreChariot
	case core.Cannon:
		return scoreCannon
	case core.Horse:
		return scoreHorse
	case core.Advisor:
		return scoreAdvisor
	case core.Elephant:
		return scoreElephant
	case core.Soldier:
		return scoreSoldier
	default:
		return 0
	}
}

// 位置附加分表（以己方在下方为视角：row=0 为对方底线，row=9 为己方底线）。
// 红方查表用 row = 9 - y；黑方查表用 row = y。
type pstTable [core.BoardRows][core.BoardCols]int

var pstChariot = pstTable{
	{14, 14, 12, 18, 16, 18, 12, 14, 14},
	{16, 20, 18, 24, 26, 24, 18, 20, 16},
	{12, 12, 12, 18, 18, 18, 12, 12, 12},
	{12, 18, 16, 22, 22, 22, 16, 18, 12},
	{12, 14, 12, 18, 18, 18, 12, 14, 12},
	{12, 16, 14, 20, 20, 20, 14, 16, 12},
	{6, 10, 8, 14, 14, 14, 8, 10, 6},
	{4, 8, 6, 14, 12, 14, 6, 8, 4},
	{8, 4, 8, 16, 8, 16, 8, 4, 8},
	{-2, 10, 6, 14, 12, 14, 6, 10, -2},
}

var pstHorse = pstTable{
	{4, 8, 16, 12, 4, 12, 16, 8, 4},
	{4, 10, 28, 16, 8, 16, 28, 10, 4},
	{12, 14, 16, 20, 18, 20, 16, 14, 12},
	{8, 24, 18, 24, 20, 24, 18, 24, 8},
	{6, 16, 14, 18, 16, 18, 14, 16, 6},
	{4, 12, 16, 14, 12, 14, 16, 12, 4},
	{2, 6, 8, 6, 10, 6, 8, 6, 2},
	{4, 2, 8, 8, 4, 8, 8, 2, 4},
	{0, 2, 4, 4, -2, 4, 4, 2, 0},
	{0, -4, 0, 0, 0, 0, 0, -4, 0},
}

var pstCannon = pstTable{
	{6, 4, 0, -10, -12, -10, 0, 4, 6},
	{2, 2, 0, -4, -14, -4, 0, 2, 2},
	{2, 2, 0, -10, -8, -10, 0, 2, 2},
	{0, 0, -2, 4, 10, 4, -2, 0, 0},
	{0, 0, 0, 2, 8, 2, 0, 0, 0},
	{-2, 0, 4, 2, 6, 2, 4, 0, -2},
	{0, 0, 0, 2, 4, 2, 0, 0, 0},
	{4, 0, 8, 6, 14, 6, 8, 0, 4},
	{0, 2, 4, 6, 6, 6, 4, 2, 0},
	{0, 0, 2, 6, 6, 6, 2, 0, 0},
}

var pstSoldier = pstTable{
	{0, 3, 6, 9, 12, 9, 6, 3, 0},
	{18, 36, 56, 80, 120, 80, 56, 36, 18},
	{14, 26, 42, 60, 80, 60, 42, 26, 14},
	{10, 20, 30, 34, 40, 34, 30, 20, 10},
	{6, 12, 18, 18, 20, 18, 18, 12, 6},
	{2, 0, 8, 0, 8, 0, 8, 0, 2},
	{0, 0, -2, 0, 4, 0, -2, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
}

var pstAdvisor = pstTable{
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 2, 0, 2, 0, 0, 0},
	{0, 0, 0, 0, 8, 0, 0, 0, 0},
	{0, 0, 0, 4, 0, 4, 0, 0, 0},
}

var pstElephant = pstTable{
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 4, 0, 0, 0, 4, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 10, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 6, 0, 0, 0, 6, 0, 0},
}

var pstGeneral = pstTable{
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 1, 2, 1, 0, 0, 0},
	{0, 0, 0, 2, 4, 2, 0, 0, 0},
	{0, 0, 0, 6, 10, 6, 0, 0, 0},
}

func positionBonus(p core.Piece, x, y int) int {
	row := y
	if p.Side == core.Red {
		row = core.BoardRows - 1 - y
	}
	switch p.Type {
	case core.Chariot:
		return pstChariot[row][x]
	case core.Horse:
		return pstHorse[row][x]
	case core.Cannon:
		return pstCannon[row][x]
	case core.Soldier:
		return pstSoldier[row][x]
	case core.Advisor:
		return pstAdvisor[row][x]
	case core.Elephant:
		return pstElephant[row][x]
	case core.General:
		return pstGeneral[row][x]
	default:
		return 0
	}
}

// Evaluate 从 side 阵营视角评估当前盘面分数（正值代表 side 占优）。
func Evaluate(b *core.Board, side core.Side) int {
	redScore := 0
	blackScore := 0

	for y := 0; y < core.BoardRows; y++ {
		for x := 0; x < core.BoardCols; x++ {
			p := b[y][x]
			if p.IsEmpty() {
				continue
			}
			val := PieceValue(p.Type) + positionBonus(p, x, y)
			if p.Side == core.Red {
				redScore += val
			} else {
				blackScore += val
			}
		}
	}

	if side == core.Red {
		return redScore - blackScore
	}
	return blackScore - redScore
}
