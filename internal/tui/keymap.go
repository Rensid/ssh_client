package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func keyToBytes(msg tea.KeyMsg) []byte {
	k := tea.Key(msg)

	if k.Type == tea.KeyRunes || k.Type == tea.KeySpace {
		if k.Alt {
			return append([]byte{0x1b}, []byte(string(k.Runes))...)
		}
		return []byte(string(k.Runes))
	}

	if k.Type >= 0 && k.Type <= 127 {
		if k.Alt {
			return []byte{0x1b, byte(k.Type)}
		}
		return []byte{byte(k.Type)}
	}

	seq := specialKeySequence(k.Type, k.Alt)
	if seq != nil {
		return seq
	}

	return []byte(msg.String())
}

func specialKeySequence(kt tea.KeyType, alt bool) []byte {
	var seq string
	switch kt {
	case tea.KeyUp:
		seq = "\x1b[A"
	case tea.KeyDown:
		seq = "\x1b[B"
	case tea.KeyRight:
		seq = "\x1b[C"
	case tea.KeyLeft:
		seq = "\x1b[D"

	case tea.KeyHome:
		seq = "\x1b[H"
	case tea.KeyEnd:
		seq = "\x1b[F"
	case tea.KeyPgUp:
		seq = "\x1b[5~"
	case tea.KeyPgDown:
		seq = "\x1b[6~"
	case tea.KeyInsert:
		seq = "\x1b[2~"
	case tea.KeyDelete:
		seq = "\x1b[3~"

	case tea.KeyShiftUp:
		seq = "\x1b[1;2A"
	case tea.KeyShiftDown:
		seq = "\x1b[1;2B"
	case tea.KeyShiftRight:
		seq = "\x1b[1;2C"
	case tea.KeyShiftLeft:
		seq = "\x1b[1;2D"
	case tea.KeyShiftHome:
		seq = "\x1b[1;2H"
	case tea.KeyShiftEnd:
		seq = "\x1b[1;2F"

	case tea.KeyCtrlUp:
		seq = "\x1b[1;5A"
	case tea.KeyCtrlDown:
		seq = "\x1b[1;5B"
	case tea.KeyCtrlRight:
		seq = "\x1b[1;5C"
	case tea.KeyCtrlLeft:
		seq = "\x1b[1;5D"
	case tea.KeyCtrlHome:
		seq = "\x1b[1;5H"
	case tea.KeyCtrlEnd:
		seq = "\x1b[1;5F"
	case tea.KeyCtrlPgUp:
		seq = "\x1b[5;5~"
	case tea.KeyCtrlPgDown:
		seq = "\x1b[6;5~"

	case tea.KeyCtrlShiftUp:
		seq = "\x1b[1;6A"
	case tea.KeyCtrlShiftDown:
		seq = "\x1b[1;6B"
	case tea.KeyCtrlShiftRight:
		seq = "\x1b[1;6C"
	case tea.KeyCtrlShiftLeft:
		seq = "\x1b[1;6D"
	case tea.KeyCtrlShiftHome:
		seq = "\x1b[1;6H"
	case tea.KeyCtrlShiftEnd:
		seq = "\x1b[1;6F"

	case tea.KeyShiftTab:
		seq = "\x1b[Z"

	case tea.KeyF1:
		seq = "\x1bOP"
	case tea.KeyF2:
		seq = "\x1bOQ"
	case tea.KeyF3:
		seq = "\x1bOR"
	case tea.KeyF4:
		seq = "\x1bOS"
	case tea.KeyF5:
		seq = "\x1b[15~"
	case tea.KeyF6:
		seq = "\x1b[17~"
	case tea.KeyF7:
		seq = "\x1b[18~"
	case tea.KeyF8:
		seq = "\x1b[19~"
	case tea.KeyF9:
		seq = "\x1b[20~"
	case tea.KeyF10:
		seq = "\x1b[21~"
	case tea.KeyF11:
		seq = "\x1b[23~"
	case tea.KeyF12:
		seq = "\x1b[24~"
	case tea.KeyF13:
		seq = "\x1b[25~"
	case tea.KeyF14:
		seq = "\x1b[26~"
	case tea.KeyF15:
		seq = "\x1b[28~"
	case tea.KeyF16:
		seq = "\x1b[29~"
	case tea.KeyF17:
		seq = "\x1b[31~"
	case tea.KeyF18:
		seq = "\x1b[32~"
	case tea.KeyF19:
		seq = "\x1b[33~"
	case tea.KeyF20:
		seq = "\x1b[34~"
	}

	if seq == "" {
		return nil
	}

	if alt {
		return append([]byte{0x1b}, []byte(seq[1:])...)
	}

	return []byte(seq)
}
