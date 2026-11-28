package gocui

// WriteToTerminal sends the terminal an escape sequence that tcell has no call
// for. It goes out between two frames, since tcell writes a frame in one piece
// through the same tty.
func (g *Gui) WriteToTerminal(sequence string) {
	if sequence == "" {
		return
	}

	if tty, ok := g.screen.Tty(); ok {
		_, _ = tty.Write([]byte(sequence))
	}
}
