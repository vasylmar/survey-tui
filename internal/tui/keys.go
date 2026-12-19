package tui

import "charm.land/bubbles/v2/key"

type keyMap struct {
	Up         key.Binding
	Down       key.Binding
	Select     key.Binding
	Pick       key.Binding
	Next       key.Binding
	Prev       key.Binding
	First      key.Binding
	Last       key.Binding
	ScrollDown key.Binding
	ScrollUp   key.Binding
	Help       key.Binding
	Quit       key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Up:         key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
		Down:       key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
		Select:     key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("enter", "choose")),
		Pick:       key.NewBinding(key.WithKeys("1", "2", "3", "4", "5", "6", "7", "8", "9"), key.WithHelp("1-9", "choose option")),
		Next:       key.NewBinding(key.WithKeys("l", "n", "right"), key.WithHelp("l/n", "next question")),
		Prev:       key.NewBinding(key.WithKeys("h", "p", "left"), key.WithHelp("h/p", "previous question")),
		First:      key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "first question")),
		Last:       key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "last question")),
		ScrollDown: key.NewBinding(key.WithKeys("ctrl+d", "pgdown"), key.WithHelp("ctrl+d", "scroll down")),
		ScrollUp:   key.NewBinding(key.WithKeys("ctrl+u", "pgup"), key.WithHelp("ctrl+u", "scroll up")),
		Help:       key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more keys")),
		Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Down, k.Up, k.Select, k.Next, k.Prev, k.Quit, k.Help}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Down, k.Up, k.Select, k.Pick},
		{k.Next, k.Prev, k.First, k.Last},
		{k.ScrollDown, k.ScrollUp, k.Help, k.Quit},
	}
}
