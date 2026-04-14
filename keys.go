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
	OpenFinder    key.Binding
	OpenCode      key.Binding
	OpenCmux      key.Binding
	Refresh       key.Binding
	Settings      key.Binding
	Help          key.Binding
	Quit          key.Binding
	Back          key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Navigate:      key.NewBinding(key.WithKeys("j", "k"), key.WithHelp("j/k", "navigate")),
		Select:        key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "cd to project")),
		Detail:        key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "detail view")),
		Filter:        key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search/filter")),
		TagFilter:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "cycle tag filter")),
		TagManage:     key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "manage tags")),
		AddProject:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add project")),
		RemoveProject: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "remove project")),
		OpenFinder:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "open in Finder")),
		OpenCode:      key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "open in VS Code")),
		OpenCmux:      key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "new cmux workspace")),
		Refresh:       key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Settings:      key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "settings")),
		Help:          key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:          key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		Back:          key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Select, k.Filter, k.Detail, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Navigate, k.Select, k.Detail, k.Filter, k.TagFilter},
		{k.OpenFinder, k.OpenCode, k.OpenCmux, k.Refresh},
		{k.TagManage, k.AddProject, k.RemoveProject, k.Settings},
		{k.Help, k.Quit, k.Back},
	}
}
