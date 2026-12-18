package core

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func forwardDir(side Side) int {
	if side == Red {
		return 1
	}
	return -1
}

func inPalace(c Coord, side Side) bool {
	if c.X < 3 || c.X > 5 {
		return false
	}
	if side == Red {
		return c.Y >= 0 && c.Y <= 2
	}
	if side == Black {
		return c.Y >= 7 && c.Y <= 9
	}
	return false
}

func hasCrossedRiver(c Coord, side Side) bool {
	if side == Red {
		return c.Y >= 5
	}
	if side == Black {
		return c.Y <= 4
	}
	return false
}

// canPseudoMove 仅检查单步棋子几何走法、蹩脚/塞眼/炮架以及目标不可为己方子，
// 不检查走子后的“送将/将帅照面”。
func canPseudoMove(b *Board, from, to Coord) error {
	if !from.InBounds() || !to.InBounds() {
		return ErrInvalidCoord
	}
	if from == to {
		return ErrIllegalMove
	}

	piece := b.At(from)
	if piece.IsEmpty() {
		return ErrNoPiece
	}
	target := b.At(to)
	if !target.IsEmpty() && target.Side == piece.Side {
		return ErrSameSideTarget
	}

	dx := to.X - from.X
	dy := to.Y - from.Y
	adx := abs(dx)
	ady := abs(dy)

	switch piece.Type {
	case Chariot:
		if dx != 0 && dy != 0 {
			return ErrIllegalMove
		}
		if b.CountBetween(from, to) != 0 {
			return ErrIllegalMove
		}
		return nil

	case Cannon:
		if dx != 0 && dy != 0 {
			return ErrIllegalMove
		}
		between := b.CountBetween(from, to)
		if target.IsEmpty() {
			if between != 0 {
				return ErrIllegalMove
			}
			return nil
		}
		if between != 1 {
			return ErrIllegalMove
		}
		return nil

	case Horse:
		if !((adx == 1 && ady == 2) || (adx == 2 && ady == 1)) {
			return ErrIllegalMove
		}
		// 整数除法向零取整：步长为 2 的方向刚好取 ±1，步长为 1 的方向取 0，即马腿位置
		leg := Coord{X: from.X + dx/2, Y: from.Y + dy/2}
		if !b.At(leg).IsEmpty() {
			return ErrIllegalMove
		}
		return nil

	case Elephant:
		if adx != 2 || ady != 2 {
			return ErrIllegalMove
		}
		if hasCrossedRiver(from, piece.Side) || hasCrossedRiver(to, piece.Side) {
			return ErrIllegalMove
		}
		eye := Coord{X: from.X + dx/2, Y: from.Y + dy/2}
		if !b.At(eye).IsEmpty() {
			return ErrIllegalMove
		}
		return nil

	case Advisor:
		if adx != 1 || ady != 1 {
			return ErrIllegalMove
		}
		if !inPalace(from, piece.Side) || !inPalace(to, piece.Side) {
			return ErrIllegalMove
		}
		return nil

	case General:
		if adx+ady != 1 {
			return ErrIllegalMove
		}
		if !inPalace(from, piece.Side) || !inPalace(to, piece.Side) {
			return ErrIllegalMove
		}
		return nil

	case Soldier:
		if adx+ady != 1 {
			return ErrIllegalMove
		}
		fwd := forwardDir(piece.Side)
		// 兵/卒不能后退
		if dy == -fwd {
			return ErrIllegalMove
		}
		// 未过河不能横走
		if dx != 0 && !hasCrossedRiver(from, piece.Side) {
			return ErrIllegalMove
		}
		return nil

	default:
		return ErrIllegalMove
	}
}

// ValidateMove 校验在当前盘面 b 上，阵营 side 执行走法 m 是否完全合法
// （包含回合归属、子力走法、以及走后不可被将军/不可将帅照面）。
func ValidateMove(b *Board, side Side, m Move) error {
	if !m.From.InBounds() || !m.To.InBounds() {
		return ErrInvalidCoord
	}
	piece := b.At(m.From)
	if piece.IsEmpty() {
		return ErrNoPiece
	}
	if piece.Side != side {
		return ErrWrongTurn
	}
	if err := canPseudoMove(b, m.From, m.To); err != nil {
		return err
	}

	// 值拷贝模拟落子，校验是否送将或将帅照面
	next := *b
	next.Set(m.To, piece)
	next.Set(m.From, Piece{})
	if next.GeneralsFacing() || next.IsInCheck(side) {
		return ErrSelfCheck
	}
	return nil
}

// pseudoTargetsFor 生成单个棋子的所有候选目标格（不验证送将），
// 避免对全盘 90 格盲扫。
func pseudoTargetsFor(b *Board, from Coord) []Coord {
	p := b.At(from)
	if p.IsEmpty() {
		return nil
	}

	var targets []Coord
	tryAdd := func(to Coord) {
		if canPseudoMove(b, from, to) == nil {
			targets = append(targets, to)
		}
	}

	switch p.Type {
	case Chariot, Cannon:
		dirs := [4]Coord{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		for _, d := range dirs {
			jumped := false
			for step := 1; ; step++ {
				to := Coord{X: from.X + d.X*step, Y: from.Y + d.Y*step}
				if !to.InBounds() {
					break
				}
				dst := b[to.Y][to.X]
				if p.Type == Chariot {
					if dst.IsEmpty() {
						targets = append(targets, to)
					} else {
						if dst.Side != p.Side {
							targets = append(targets, to)
						}
						break
					}
				} else { // Cannon
					if !jumped {
						if dst.IsEmpty() {
							targets = append(targets, to)
						} else {
							jumped = true
						}
					} else if !dst.IsEmpty() {
						if dst.Side != p.Side {
							targets = append(targets, to)
						}
						break
					}
				}
			}
		}

	case Horse:
		for _, d := range [8]Coord{
			{1, 2}, {-1, 2}, {1, -2}, {-1, -2},
			{2, 1}, {2, -1}, {-2, 1}, {-2, -1},
		} {
			tryAdd(Coord{X: from.X + d.X, Y: from.Y + d.Y})
		}

	case Elephant:
		for _, d := range [4]Coord{{2, 2}, {2, -2}, {-2, 2}, {-2, -2}} {
			tryAdd(Coord{X: from.X + d.X, Y: from.Y + d.Y})
		}

	case Advisor:
		for _, d := range [4]Coord{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			tryAdd(Coord{X: from.X + d.X, Y: from.Y + d.Y})
		}

	case General:
		for _, d := range [4]Coord{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			tryAdd(Coord{X: from.X + d.X, Y: from.Y + d.Y})
		}

	case Soldier:
		fwd := forwardDir(p.Side)
		tryAdd(Coord{X: from.X, Y: from.Y + fwd})
		if hasCrossedRiver(from, p.Side) {
			tryAdd(Coord{X: from.X - 1, Y: from.Y})
			tryAdd(Coord{X: from.X + 1, Y: from.Y})
		}
	}

	return targets
}

// LegalMovesFrom 返回位于 from 的棋子的所有完全合法落点（已过滤送将与照面）。
func LegalMovesFrom(b *Board, side Side, from Coord) []Coord {
	p := b.At(from)
	if p.IsEmpty() || p.Side != side {
		return nil
	}
	candidates := pseudoTargetsFor(b, from)
	legal := make([]Coord, 0, len(candidates))
	for _, to := range candidates {
		next := *b
		next.Set(to, p)
		next.Set(from, Piece{})
		if !next.GeneralsFacing() && !next.IsInCheck(side) {
			legal = append(legal, to)
		}
	}
	return legal
}

// AllLegalMoves 生成 side 方在当前盘面下的全部合法走法。
func AllLegalMoves(b *Board, side Side) []Move {
	var moves []Move
	for y := 0; y < BoardRows; y++ {
		for x := 0; x < BoardCols; x++ {
			if b[y][x].Side != side {
				continue
			}
			from := Coord{X: x, Y: y}
			for _, to := range LegalMovesFrom(b, side, from) {
				moves = append(moves, Move{From: from, To: to})
			}
		}
	}
	return moves
}

// HasAnyLegalMove 快速判断 side 方是否至少存在一步合法着法（找到即短路返回）。
func HasAnyLegalMove(b *Board, side Side) bool {
	for y := 0; y < BoardRows; y++ {
		for x := 0; x < BoardCols; x++ {
			p := b[y][x]
			if p.Side != side {
				continue
			}
			from := Coord{X: x, Y: y}
			for _, to := range pseudoTargetsFor(b, from) {
				next := *b
				next.Set(to, p)
				next.Set(from, Piece{})
				if !next.GeneralsFacing() && !next.IsInCheck(side) {
					return true
				}
			}
		}
	}
	return false
}

// HasSufficientMaterial 判断双方是否至少还有一方保留进攻子力（车/马/炮/兵卒）。
// 若双方仅剩将帅、仕士、相象，则任何一方都不可能将死对方。
func HasSufficientMaterial(b *Board) bool {
	for y := 0; y < BoardRows; y++ {
		for x := 0; x < BoardCols; x++ {
			switch b[y][x].Type {
			case Chariot, Horse, Cannon, Soldier:
				return true
			}
		}
	}
	return false
}
