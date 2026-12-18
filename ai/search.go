package ai

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/CXeon/xiangqi/core"
)

const (
	mateScore    = 100000
	infScore     = 1000000
	maxSearchPly = 32
	maxQDepth    = 4
)

var ErrNoLegalMoves = errors.New("当前局面没有合法走法")

// Difficulty 表示电脑 AI 的难度等级。
type Difficulty uint8

const (
	LevelEasy Difficulty = iota
	LevelNormal
	LevelHard
)

func (d Difficulty) String() string {
	switch d {
	case LevelEasy:
		return "入门"
	case LevelNormal:
		return "进阶"
	case LevelHard:
		return "挑战"
	default:
		return "进阶"
	}
}

type searchConfig struct {
	maxDepth   int
	useQuiesce bool
	timeBudget time.Duration
	noiseBand  int // 允许在最优分值 noiseBand 范围内随机选着，增加开局与低难度变化
}

func configForDifficulty(d Difficulty) searchConfig {
	switch d {
	case LevelEasy:
		return searchConfig{
			maxDepth:   2,
			useQuiesce: false,
			timeBudget: 400 * time.Millisecond,
			noiseBand:  25,
		}
	case LevelHard:
		return searchConfig{
			maxDepth:   4,
			useQuiesce: true,
			timeBudget: 1500 * time.Millisecond,
			noiseBand:  0,
		}
	default: // LevelNormal
		return searchConfig{
			maxDepth:   3,
			useQuiesce: true,
			timeBudget: 900 * time.Millisecond,
			noiseBand:  6,
		}
	}
}

// Engine 是无外部依赖的中国象棋电脑对弈引擎。
type Engine struct {
	difficulty Difficulty
}

func NewEngine(d Difficulty) *Engine {
	return &Engine{difficulty: d}
}

func (e *Engine) Difficulty() Difficulty {
	return e.difficulty
}

func (e *Engine) SetDifficulty(d Difficulty) {
	e.difficulty = d
}

// ChooseMove 根据当前盘面、行棋方与历史走子，计算电脑的下一步最佳走法。
// 支持通过 ctx 随时取消思考（例如玩家悔棋、新局或退出）。
func (e *Engine) ChooseMove(ctx context.Context, board core.Board, side core.Side, history []core.MoveRecord) (core.Move, error) {
	if err := ctx.Err(); err != nil {
		return core.Move{}, err
	}
	moves := core.AllLegalMoves(&board, side)
	if len(moves) == 0 {
		return core.Move{}, ErrNoLegalMoves
	}
	if len(moves) == 1 {
		return moves[0], nil
	}

	cfg := configForDifficulty(e.difficulty)
	visited := buildVisitedCounts(board, side, history)

	searchCtx, cancel := context.WithTimeout(ctx, cfg.timeBudget)
	defer cancel()

	s := &searcher{
		ctx:        searchCtx,
		useQuiesce: cfg.useQuiesce,
		visited:    visited,
	}

	// 迭代加深：从深度 1 逐层深入到 cfg.maxDepth，每层完成后更新最优着法。
	// 预先按静态启发排序，即便极端情况下第 1 层被超时打断，兜底着法也是最优候选。
	orderMoves(&board, moves, core.Move{}, false, core.Move{})
	bestMove := moves[0]
	var lastRootScores []scoredMove

	for depth := 1; depth <= cfg.maxDepth; depth++ {
		if ctx.Err() != nil {
			return core.Move{}, ctx.Err()
		}
		if depth > 1 && searchCtx.Err() != nil {
			break
		}

		rootMoves := make([]core.Move, len(moves))
		copy(rootMoves, moves)
		orderMoves(&board, rootMoves, bestMove, depth > 1, core.Move{})

		bestScore := -infScore
		iterBest := rootMoves[0]
		iterScores := make([]scoredMove, 0, len(rootMoves))
		aborted := false

		for _, m := range rootMoves {
			next := board
			applyOnBoard(&next, m)

			// 若启用了 noiseBand，则将根节点下界放宽至 bestScore - noiseBand - 1，
			// 确保任何真正劣于 noiseBand 的着法都会 fail-low 在阈值之外，不会被误判为与最优解同分。
			rootAlpha := -infScore
			if bestScore > -infScore/2 {
				if cfg.noiseBand > 0 {
					rootAlpha = bestScore - cfg.noiseBand - 1
				} else {
					rootAlpha = bestScore
				}
			}

			nextKey := posKey{board: next, side: side.Opponent()}
			prevRepeats := s.visited[nextKey]

			s.visited[nextKey]++
			score, stop := s.negamax(&next, side.Opponent(), depth-1, 1, -infScore, -rootAlpha)
			s.visited[nextKey]--

			if stop {
				aborted = true
				break
			}
			score = -score

			// 若该步走完直接回到历史中已出现过的同手局面，施加轻度惩罚以防空转，但不掩盖杀棋/防杀判断
			if prevRepeats >= 1 && score > -mateScore/2 && score < mateScore/2 {
				score -= 35 * prevRepeats
			}

			if score > rootAlpha {
				iterScores = append(iterScores, scoredMove{move: m, score: score})
			}
			if score > bestScore {
				bestScore = score
				iterBest = m
			}
		}

		if aborted {
			if ctx.Err() != nil {
				return core.Move{}, ctx.Err()
			}
			break
		}

		bestMove = iterBest
		lastRootScores = iterScores

		// 已发现必胜杀棋，提前结束迭代
		if bestScore >= mateScore-maxSearchPly {
			break
		}
	}

	if ctx.Err() != nil {
		return core.Move{}, ctx.Err()
	}

	// 在接近最优分的候选着法中按噪声窗口微调随机选择（低难度更有变化，避免每盘完全一样）
	if cfg.noiseBand > 0 && len(lastRootScores) > 1 {
		topScore := lastRootScores[0].score
		for _, sm := range lastRootScores[1:] {
			if sm.score > topScore {
				topScore = sm.score
			}
		}
		// 涉及杀棋或被杀时不加随机性
		if topScore < mateScore/2 && topScore > -mateScore/2 {
			candidates := make([]core.Move, 0, 4)
			for _, sm := range lastRootScores {
				if topScore-sm.score <= cfg.noiseBand {
					candidates = append(candidates, sm.move)
				}
			}
			if len(candidates) > 0 {
				return candidates[rand.IntN(len(candidates))], nil
			}
		}
	}

	return bestMove, nil
}

type posKey struct {
	board core.Board
	side  core.Side
}

type scoredMove struct {
	move  core.Move
	score int
}

type searcher struct {
	ctx        context.Context
	useQuiesce bool
	visited    map[posKey]int
	killers    [maxSearchPly]core.Move
	nodes      int
}

func (s *searcher) shouldAbort() bool {
	s.nodes++
	if s.nodes&511 == 0 {
		return s.ctx.Err() != nil
	}
	return false
}

func (s *searcher) negamax(b *core.Board, side core.Side, depth, ply, alpha, beta int) (int, bool) {
	if s.shouldAbort() {
		return 0, true
	}

	// 仅在真正形成三次同手循环时截断，避免 2 次重复误截断真实战术或反转正负号；
	// 若当前方正被将军，说明对手构成长将（象棋规则长将判负），当前方大优。
	if ply > 0 && s.visited[posKey{board: *b, side: side}] >= 3 {
		if b.IsInCheck(side) {
			return mateScore/2 - ply, false
		}
		return 0, false
	}

	if depth <= 0 || ply >= maxSearchPly-1 {
		if s.useQuiesce {
			return s.quiesce(b, side, ply, 0, alpha, beta)
		}
		return Evaluate(b, side), false
	}

	moves := core.AllLegalMoves(b, side)
	if len(moves) == 0 {
		// 中国象棋中将死与困毙均为负，优先选择更快将死对手、延缓自身被将死
		return -mateScore + ply, false
	}

	orderMoves(b, moves, core.Move{}, false, s.killers[ply])

	bestScore := -infScore
	for _, m := range moves {
		isCapture := !b[m.To.Y][m.To.X].IsEmpty()
		next := *b
		applyOnBoard(&next, m)
		nextKey := posKey{board: next, side: side.Opponent()}

		s.visited[nextKey]++
		score, aborted := s.negamax(&next, side.Opponent(), depth-1, ply+1, -beta, -alpha)
		s.visited[nextKey]--

		if aborted {
			return 0, true
		}
		score = -score

		if score > bestScore {
			bestScore = score
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			if !isCapture && ply < maxSearchPly {
				s.killers[ply] = m
			}
			break
		}
	}

	return bestScore, false
}

// quiesce 静态搜索：在叶节点继续搜索吃子序列，消除“水平线效应”导致的送子失误。
func (s *searcher) quiesce(b *core.Board, side core.Side, ply, qDepth, alpha, beta int) (int, bool) {
	if s.shouldAbort() {
		return 0, true
	}

	inCheck := b.IsInCheck(side)
	if !inCheck {
		standPat := Evaluate(b, side)
		if standPat >= beta {
			return beta, false
		}
		if standPat > alpha {
			alpha = standPat
		}
		if qDepth >= maxQDepth || ply >= maxSearchPly-1 {
			return alpha, false
		}
	} else if qDepth >= maxQDepth || ply >= maxSearchPly-1 {
		if !core.HasAnyLegalMove(b, side) {
			return -mateScore + ply, false
		}
		return Evaluate(b, side), false
	}

	allMoves := core.AllLegalMoves(b, side)
	if len(allMoves) == 0 {
		return -mateScore + ply, false
	}

	var candidates []core.Move
	if inCheck {
		// 被将军时必须考虑所有应将着法
		candidates = allMoves
	} else {
		standPat := Evaluate(b, side)
		for _, m := range allMoves {
			victim := b[m.To.Y][m.To.X]
			if victim.IsEmpty() {
				continue
			}
			// 安全 Delta 剪枝：即便白吃掉该子仍远低于 alpha 时跳过
			if standPat+PieceValue(victim.Type)+200 < alpha {
				continue
			}
			candidates = append(candidates, m)
		}
	}

	if len(candidates) == 0 {
		return alpha, false
	}

	orderMoves(b, candidates, core.Move{}, false, core.Move{})

	for _, m := range candidates {
		next := *b
		applyOnBoard(&next, m)
		score, aborted := s.quiesce(&next, side.Opponent(), ply+1, qDepth+1, -beta, -alpha)
		if aborted {
			return 0, true
		}
		score = -score
		if score >= beta {
			return beta, false
		}
		if score > alpha {
			alpha = score
		}
	}

	return alpha, false
}

func applyOnBoard(b *core.Board, m core.Move) {
	b[m.To.Y][m.To.X] = b[m.From.Y][m.From.X]
	b[m.From.Y][m.From.X] = core.Piece{}
}

func buildVisitedCounts(current core.Board, currentTurn core.Side, history []core.MoveRecord) map[posKey]int {
	counts := make(map[posKey]int, len(history)+8)
	counts[posKey{board: current, side: currentTurn}] = 1
	cur := current
	for i := len(history) - 1; i >= 0; i-- {
		rec := history[i]
		cur.Set(rec.Move.From, rec.Piece)
		cur.Set(rec.Move.To, rec.Captured)
		counts[posKey{board: cur, side: rec.Piece.Side}]++
	}
	return counts
}

// orderMoves 对着法按 PV > MVV-LVA 吃子 > Killer > 位置增益原地排序（使用栈缓冲零堆分配）。
func orderMoves(b *core.Board, moves []core.Move, pvMove core.Move, hasPV bool, killer core.Move) {
	n := len(moves)
	if n <= 1 {
		return
	}
	var stackScores [128]int
	var scores []int
	if n <= len(stackScores) {
		scores = stackScores[:n]
	} else {
		scores = make([]int, n)
	}

	for i, m := range moves {
		if hasPV && m == pvMove {
			scores[i] = 1000000
			continue
		}
		attacker := b[m.From.Y][m.From.X]
		victim := b[m.To.Y][m.To.X]
		if !victim.IsEmpty() {
			scores[i] = 100000 + PieceValue(victim.Type)*10 - PieceValue(attacker.Type)
			continue
		}
		if m == killer && (killer.From != killer.To) {
			scores[i] = 50000
			continue
		}
		scores[i] = positionBonus(attacker, m.To.X, m.To.Y) - positionBonus(attacker, m.From.X, m.From.Y)
	}

	// 棋局合法着法通常在 30~50 步左右，原地插入排序缓存友好且零分配
	for i := 1; i < n; i++ {
		sc := scores[i]
		mv := moves[i]
		j := i - 1
		for j >= 0 && scores[j] < sc {
			scores[j+1] = scores[j]
			moves[j+1] = moves[j]
			j--
		}
		scores[j+1] = sc
		moves[j+1] = mv
	}
}
