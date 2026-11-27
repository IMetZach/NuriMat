// Copyright (C) 2026 NuriNet contributors
// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"context"
	"strings"

	"github.com/sahilm/fuzzy"
)

// Command is a registrable action for the command palette.
type Command struct {
	ID          string
	Title       string
	Description string
	Category    string
	Aliases     []string
	Handler     func(ctx context.Context) error
}

// Registry holds palette commands.
type Registry struct {
	cmds []Command
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Register adds a command. A later registration with the same ID replaces the earlier one.
func (r *Registry) Register(c Command) {
	for i, existing := range r.cmds {
		if existing.ID == c.ID {
			r.cmds[i] = c
			return
		}
	}
	r.cmds = append(r.cmds, c)
}

// All returns a copy of the registered commands.
func (r *Registry) All() []Command {
	out := make([]Command, len(r.cmds))
	copy(out, r.cmds)
	return out
}

// Get returns a command by ID.
func (r *Registry) Get(id string) (Command, bool) {
	for _, c := range r.cmds {
		if c.ID == id {
			return c, true
		}
	}
	return Command{}, false
}

// Filter returns commands matching query. An empty query returns every command.
func (r *Registry) Filter(query string) []Command {
	query = strings.TrimSpace(query)
	all := r.All()
	if query == "" {
		return all
	}
	targets := make([]string, len(all))
	for i, c := range all {
		parts := []string{c.ID, c.Title, c.Description, c.Category}
		parts = append(parts, c.Aliases...)
		targets[i] = strings.Join(parts, " ")
	}
	matches := fuzzy.Find(query, targets)
	out := make([]Command, 0, len(matches))
	for _, m := range matches {
		out = append(out, all[m.Index])
	}
	return out
}
