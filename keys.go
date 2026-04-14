package main

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Navigate      key.Binding
	Select        key.Binding
	Detail        key.Binding
	Filter        key.Binding
	TagFilter     key.Binding
	TagManage     key.Binding
	AddProject    key.Binding
	RemoveProject key.Binding
	Settings      key.Binding
	Help          key.Binding
	Quit          key.Binding
	Back          key.Binding
	Open          key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Navigate:      key.NewBinding(key.WithKeys("j", "k"), key.WithHelp("j/k", "navigate")),
		Select:        key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select project")),
		Detail:        key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "detail view")),
		Filter:        key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		TagFilter:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "cycle tag filter")),
		TagManage:     key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "manage tags")),
		AddProject:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add project")),
		RemoveProject: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "remove project")),
		Settings:      key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "settings")),
		Help:          key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:          key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		Back:          key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Open:          key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "open in Finder")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Select, k.Detail, k.Filter, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Navigate, k.Select, k.Detail, k.Filter},
		{k.TagFilter, k.TagManage, k.AddProject, k.RemoveProject},
		{k.Settings, k.Open, k.Help, k.Quit},
	}
}
