package term

import (
	"bufio"
	"io"
	"sync"

	"github.com/hinshun/vt10x"
)

type Engine struct {
	mu   sync.Mutex
	term vt10x.Terminal

	cols int
	rows int
}

func NewEngine(cols, rows int) *Engine {
	t := vt10x.New(
		vt10x.WithSize(cols, rows),
	)
	return &Engine{
		term: t,
		cols: cols,
		rows: rows,
	}
}

func (e *Engine) Resize(cols, rows int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cols = cols
	e.rows = rows
	e.term.Resize(cols, rows)
}

func (e *Engine) Feed(p []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.term.Write(p)
}

func (e *Engine) Parse(br *bufio.Reader) error {
	return e.term.Parse(br)
}

func (e *Engine) Size() (cols, rows int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cols, e.rows
}

type Screen struct {
	Cols   int
	Rows   int
	Cells  [][]Cell
	Cursor Cursor
}

type Cell struct {
	Char rune
	FG   vt10x.Color
	BG   vt10x.Color
	Bold bool
	Dim  bool
}

type Cursor struct {
	X       int
	Y       int
	Visible bool
}

func (e *Engine) Snapshot() Screen {
	e.mu.Lock()
	defer e.mu.Unlock()

	cols, rows := e.term.Size()
	cur := e.term.Cursor()

	snap := Screen{
		Cols:  cols,
		Rows:  rows,
		Cells: make([][]Cell, rows),
		Cursor: Cursor{
			X:       cur.X,
			Y:       cur.Y,
			Visible: e.term.CursorVisible(),
		},
	}

	for y := 0; y < rows; y++ {
		snap.Cells[y] = make([]Cell, cols)
		for x := 0; x < cols; x++ {
			g := e.term.Cell(x, y)
			snap.Cells[y][x] = Cell{
				Char: g.Char,
				FG:   g.FG,
				BG:   g.BG,
				Bold: g.Mode&(1<<3) != 0,
				Dim:  false,
			}
		}
	}

	return snap
}

func (e *Engine) StringWriter() io.Writer {
	return &engineWriter{e: e}
}

type engineWriter struct {
	e *Engine
}

func (w *engineWriter) Write(p []byte) (int, error) {
	w.e.Feed(p)
	return len(p), nil
}
