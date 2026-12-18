package core

import "strings"

// Board 采用固定值数组 [10][9]Piece 表示棋盘。
// 按值传递即可实现零堆分配的快照与推演拷贝。
type Board [BoardRows][BoardCols]Piece

type piecePlacement struct {
	x, y int
	typ  PieceType
}

// 红方半场初始布局，黑方按 Y = 9 - y 镜像生成。
var initialRedLayout = []piecePlacement{
	{0, 0, Chariot},
	{1, 0, Horse},
	{2, 0, Elephant},
	{3, 0, Advisor},
	{4, 0, General},
	{5, 0, Advisor},
	{6, 0, Elephant},
	{7, 0, Horse},
	{8, 0, Chariot},
	{1, 2, Cannon},
	{7, 2, Cannon},
	{0, 3, Soldier},
	{2, 3, Soldier},
	{4, 3, Soldier},
	{6, 3, Soldier},
	{8, 3, Soldier},
}

// NewInitialBoard 返回标准中国象棋初始盘面。
func NewInitialBoard() Board {
	var b Board
	for _, item := range initialRedLayout {
		b[item.y][item.x] = Piece{Side: Red, Type: item.typ}
		b[BoardRows-1-item.y][item.x] = Piece{Side: Black, Type: item.typ}
	}
	return b
}

func (b Board) At(c Coord) Piece {
	if !c.InBounds() {
		return Piece{}
	}
	return b[c.Y][c.X]
}

func (b *Board) Set(c Coord, p Piece) {
	if !c.InBounds() {
		return
	}
	b[c.Y][c.X] = p
}

// FindGeneral 查找指定阵营的将/帅位置（优先搜索九宫格，兜底全盘扫描）。
func (b *Board) FindGeneral(side Side) (Coord, bool) {
	yStart, yEnd := 0, 2
	if side == Black {
		yStart, yEnd = 7, 9
	}
	for y := yStart; y <= yEnd; y++ {
		for x := 3; x <= 5; x++ {
			p := b[y][x]
			if p.Side == side && p.Type == General {
				return Coord{X: x, Y: y}, true
			}
		}
	}
	// 兜底：兼容通过自定义 FEN 放置在非常规位置的场景
	for y := 0; y < BoardRows; y++ {
		for x := 0; x < BoardCols; x++ {
			p := b[y][x]
			if p.Side == side && p.Type == General {
				return Coord{X: x, Y: y}, true
			}
		}
	}
	return Coord{}, false
}

// CountBetween 统计同一行或同一列两点之间（不含端点）的棋子数量。
// 若两点不在同一直线或重合，返回 -1。
func (b *Board) CountBetween(from, to Coord) int {
	if from == to {
		return -1
	}
	if from.X == to.X {
		step := 1
		if to.Y < from.Y {
			step = -1
		}
		count := 0
		for y := from.Y + step; y != to.Y; y += step {
			if !b[y][from.X].IsEmpty() {
				count++
			}
		}
		return count
	}
	if from.Y == to.Y {
		step := 1
		if to.X < from.X {
			step = -1
		}
		count := 0
		for x := from.X + step; x != to.X; x += step {
			if !b[from.Y][x].IsEmpty() {
				count++
			}
		}
		return count
	}
	return -1
}

// GeneralsFacing 判断红黑双方的将帅是否处于同列且中间无子阻隔（照面）。
func (b *Board) GeneralsFacing() bool {
	redPos, okRed := b.FindGeneral(Red)
	blackPos, okBlack := b.FindGeneral(Black)
	if !okRed || !okBlack {
		return false
	}
	if redPos.X != blackPos.X {
		return false
	}
	return b.CountBetween(redPos, blackPos) == 0
}

// IsAttacked 判断 target 格是否正受到 by 阵营任一棋子的伪合法攻击。
func (b *Board) IsAttacked(target Coord, by Side) bool {
	if !target.InBounds() || by == SideNone {
		return false
	}

	// 1. 直线方向：车（中间 0 子）、炮（中间 1 子且 target 有敌子？注意：炮攻击 target 需要中间恰好 1 子）
	//    以及将/帅（相邻 1 步且在对方九宫内）。
	dirs := [4]Coord{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for _, d := range dirs {
		screenCount := 0
		for step := 1; ; step++ {
			c := Coord{X: target.X + d.X*step, Y: target.Y + d.Y*step}
			if !c.InBounds() {
				break
			}
			p := b[c.Y][c.X]
			if p.IsEmpty() {
				continue
			}
			if screenCount == 0 {
				if p.Side == by {
					if p.Type == Chariot {
						return true
					}
					if p.Type == General && step == 1 && inPalace(c, by) && inPalace(target, by) {
						return true
					}
				}
				screenCount++
			} else if screenCount == 1 {
				if p.Side == by && p.Type == Cannon {
					return true
				}
				break
			}
		}
	}

	// 2. 马（8 个日字来源点，马腿位于马的相邻格：src + (dx/2, dy/2)）
	horseDeltas := [8]Coord{
		{1, 2}, {-1, 2}, {1, -2}, {-1, -2},
		{2, 1}, {2, -1}, {-2, 1}, {-2, -1},
	}
	for _, delta := range horseDeltas {
		src := Coord{X: target.X - delta.X, Y: target.Y - delta.Y}
		if !src.InBounds() {
			continue
		}
		p := b[src.Y][src.X]
		if p.Side == by && p.Type == Horse {
			leg := Coord{X: src.X + delta.X/2, Y: src.Y + delta.Y/2}
			if b[leg.Y][leg.X].IsEmpty() {
				return true
			}
		}
	}

	// 3. 兵/卒
	// 前进攻击：来自 target.Y - forwardDir(by)
	fwd := forwardDir(by)
	backSrc := Coord{X: target.X, Y: target.Y - fwd}
	if backSrc.InBounds() {
		p := b[backSrc.Y][backSrc.X]
		if p.Side == by && p.Type == Soldier {
			return true
		}
	}
	// 过河横移攻击：来自左右相邻格（要求该兵/卒所在行已过河）
	if hasCrossedRiver(target, by) {
		for _, dx := range [2]int{-1, 1} {
			sideSrc := Coord{X: target.X + dx, Y: target.Y}
			if sideSrc.InBounds() {
				p := b[sideSrc.Y][sideSrc.X]
				if p.Side == by && p.Type == Soldier {
					return true
				}
			}
		}
	}

	// 4. 仕/士（仅当 target 在 by 九宫内时才可能被攻到）
	if inPalace(target, by) {
		for _, d := range [4]Coord{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			src := Coord{X: target.X + d.X, Y: target.Y + d.Y}
			if inPalace(src, by) {
				p := b[src.Y][src.X]
				if p.Side == by && p.Type == Advisor {
					return true
				}
			}
		}
	}

	// 5. 相/象（仅当 target 未过 by 半场时才可能被攻到）
	if !hasCrossedRiver(target, by) {
		for _, d := range [4]Coord{{2, 2}, {2, -2}, {-2, 2}, {-2, -2}} {
			src := Coord{X: target.X + d.X, Y: target.Y + d.Y}
			if src.InBounds() && !hasCrossedRiver(src, by) {
				p := b[src.Y][src.X]
				if p.Side == by && p.Type == Elephant {
					eye := Coord{X: target.X + d.X/2, Y: target.Y + d.Y/2}
					if b[eye.Y][eye.X].IsEmpty() {
						return true
					}
				}
			}
		}
	}

	return false
}

// IsInCheck 判断 side 阵营的将/帅当前是否被对方攻击（被将军）。
func (b *Board) IsInCheck(side Side) bool {
	genPos, ok := b.FindGeneral(side)
	if !ok {
		return false
	}
	return b.IsAttacked(genPos, side.Opponent())
}

// String 返回便于调试和终端查看的中文棋盘字符图（黑上红下）。
func (b Board) String() string {
	var sb strings.Builder
	for y := BoardRows - 1; y >= 0; y-- {
		for x := 0; x < BoardCols; x++ {
			p := b[y][x]
			if p.IsEmpty() {
				sb.WriteString("＋")
			} else {
				sb.WriteString(p.Name())
			}
			if x < BoardCols-1 {
				sb.WriteByte(' ')
			}
		}
		sb.WriteByte('\n')
		if y == 5 {
			sb.WriteString("── 楚河 ────── 汉界 ──\n")
		}
	}
	return sb.String()
}
