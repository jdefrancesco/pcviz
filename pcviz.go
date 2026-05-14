package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

type model struct {
	path      string
	data      []byte
	vec       []byte
	size      int64
	pageSize  int
	pageCount int
	selected  int
	err       error
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true)
	boxStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	hotStyle   = lipgloss.NewStyle().Bold(true)
)

func mincore(addr uintptr, length uintptr, vec []byte) error {
	_, _, errno := syscall.Syscall(
		syscall.SYS_MINCORE,
		addr,
		length,
		uintptr(unsafe.Pointer(&vec[0])),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

func tick() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func newModel(path string) model {
	f, err := os.Open(path)
	if err != nil {
		return model{path: path, err: err}
	}

	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return model{path: path, err: err}
	}

	size := st.Size()
	if size == 0 {
		_ = f.Close()
		return model{path: path, err: fmt.Errorf("empty file")}
	}

	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		int(size),
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)
	_ = f.Close()

	if err != nil {
		return model{path: path, err: err}
	}

	pageSize := os.Getpagesize()
	pageCount := int((size + int64(pageSize) - 1) / int64(pageSize))

	return model{
		path:      path,
		data:      data,
		size:      size,
		pageSize:  pageSize,
		pageCount: pageCount,
		vec:       make([]byte, pageCount),
	}
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.err != nil {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "left", "h":
			if m.selected > 0 {
				m.selected--
			}

		case "right", "l":
			if m.selected < m.pageCount-1 {
				m.selected++
			}

		case "down", "j":
			if m.selected+64 < m.pageCount {
				m.selected += 64
			}

		case "up", "k":
			if m.selected-64 >= 0 {
				m.selected -= 64
			}

		case "r":
			start := m.selected * m.pageSize
			if start < len(m.data) {
				_ = m.data[start]
			}
		}

	case tickMsg:
		err := mincore(
			uintptr(unsafe.Pointer(&m.data[0])),
			uintptr(len(m.data)),
			m.vec,
		)
		if err != nil {
			m.err = err
		}
		return m, tick()
	}

	return m, nil
}

func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("error: %v\n", m.err)
	}

	cached := 0
	for _, v := range m.vec {
		if v&1 == 1 {
			cached++
		}
	}

	status := "not resident"
	if m.vec[m.selected]&1 == 1 {
		status = "resident"
	}

	header := titleStyle.Render("pcviz - Linux page cache visualizer") + "\n\n"
	header += fmt.Sprintf("file: %s\n", m.path)
	header += fmt.Sprintf("size: %d bytes | page size: %d | pages: %d\n", m.size, m.pageSize, m.pageCount)
	header += fmt.Sprintf("cached: %d/%d %.2f%%\n", cached, m.pageCount, float64(cached)*100/float64(m.pageCount))
	header += fmt.Sprintf("selected: page=%d offset=0x%x status=%s\n", m.selected, m.selected*m.pageSize, status)
	header += "keys: h/l left/right | j/k up/down | r read page | q quit\n\n"

	grid := renderGrid(m)
	hex := renderHex(m)

	return header + lipgloss.JoinHorizontal(lipgloss.Top, boxStyle.Render(grid), boxStyle.Render(hex))
}

func renderGrid(m model) string {
	out := ""

	for i, v := range m.vec {
		cell := "·"
		if v&1 == 1 {
			cell = "█"
		}

		if i == m.selected {
			cell = hotStyle.Render("[" + cell + "]")
		} else {
			cell = " " + cell + " "
		}

		out += cell

		if (i+1)%32 == 0 {
			out += fmt.Sprintf("  0x%08x\n", i*m.pageSize)
		}
	}

	return out
}

func renderHex(m model) string {
	start := m.selected * m.pageSize
	end := start + 256
	if end > len(m.data) {
		end = len(m.data)
	}

	out := fmt.Sprintf("hex page %d @ 0x%x\n\n", m.selected, start)

	for off := start; off < end; off += 16 {
		out += fmt.Sprintf("%08x  ", off)

		for i := 0; i < 16; i++ {
			idx := off + i
			if idx < end {
				out += fmt.Sprintf("%02x ", m.data[idx])
			} else {
				out += "   "
			}
		}

		out += " |"

		for i := 0; i < 16; i++ {
			idx := off + i
			if idx >= end {
				break
			}

			b := m.data[idx]
			if b >= 32 && b <= 126 {
				out += string(b)
			} else {
				out += "."
			}
		}

		out += "|\n"
	}

	return out
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <file>\n", os.Args[0])
		os.Exit(1)
	}

	m := newModel(os.Args[1])
	defer func() {
		if m.data != nil {
			_ = syscall.Munmap(m.data)
		}
		fmt.Print("\033[?25h") // show cursor
	}()

	p := tea.NewProgram(
		newModel(os.Args[1]),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
