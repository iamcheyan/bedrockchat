package terminal

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// Select presents a small keyboard-driven list. Up/Down (or Ctrl-P/Ctrl-N)
// moves the cursor, Enter accepts, and Esc/Ctrl-C cancels.
func Select(in *os.File, out io.Writer, title string, options []string) (int, error) {
	if len(options) == 0 {
		return -1, errors.New("no choices available")
	}
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return -1, errors.New("interactive selection requires a terminal")
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return -1, err
	}
	defer term.Restore(fd, state)
	inpt := input{r: bufio.NewReader(in), fd: fd}
	selected := 0
	redraw := func() error {
		if _, err := fmt.Fprintf(out, "\x1b[%dA", len(options)); err != nil {
			return err
		}
		for i, option := range options {
			if _, err := fmt.Fprint(out, "\x1b[2K\r"); err != nil {
				return err
			}
			marker := "  "
			if i == selected {
				marker = "❯ "
			}
			if _, err := fmt.Fprintf(out, "%s%s\n", marker, option); err != nil {
				return err
			}
		}
		return nil
	}
	if _, err := fmt.Fprintf(out, "\n%s\n", title); err != nil {
		return -1, err
	}
	for i, option := range options {
		marker := "  "
		if i == selected {
			marker = "❯ "
		}
		if _, err := fmt.Fprintf(out, "%s%s\n", marker, option); err != nil {
			return -1, err
		}
	}
	for {
		k, text, err := inpt.next()
		if err != nil {
			return -1, err
		}
		switch k {
		case keyUp, 16:
			if selected > 0 {
				selected--
			}
			if err := redraw(); err != nil {
				return -1, err
			}
		case keyDown, 14:
			if selected+1 < len(options) {
				selected++
			}
			if err := redraw(); err != nil {
				return -1, err
			}
		case '\r', '\n':
			fmt.Fprint(out, "\n")
			return selected, nil
		case 3, 0x1b:
			fmt.Fprint(out, "\n")
			return -1, errors.New("selection canceled")
		case keyText:
			if strings.EqualFold(text, "j") && selected+1 < len(options) {
				selected++
			}
			if strings.EqualFold(text, "k") && selected > 0 {
				selected--
			}
			if err := redraw(); err != nil {
				return -1, err
			}
		}
	}
}
