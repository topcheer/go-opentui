package keymap

import "github.com/topcheer/go-opentui/core"

type Registry struct {
	bindings map[string]string
	commands map[string]func()
	keyOrder []string
	keyByCmd map[string]string
}

func New() *Registry {
	return &Registry{
		bindings: make(map[string]string),
		commands: make(map[string]func()),
		keyByCmd: make(map[string]string),
	}
}

func (r *Registry) Bind(key, command string) {
	if _, exists := r.bindings[key]; !exists {
		r.keyOrder = append(r.keyOrder, key)
	}
	r.bindings[key] = command
	if _, exists := r.keyByCmd[command]; !exists {
		r.keyByCmd[command] = key
	}
}

func (r *Registry) On(command string, fn func()) {
	r.commands[command] = fn
}

func (r *Registry) HandleKey(ev core.KeyEvent) bool {
	name := ev.String()
	command, ok := r.bindings[name]
	if !ok {
		return false
	}
	return r.Dispatch(command)
}

func (r *Registry) Dispatch(command string) bool {
	fn, ok := r.commands[command]
	if !ok {
		return false
	}
	fn()
	return true
}

func (r *Registry) KeyFor(command string) string {
	return r.keyByCmd[command]
}

func (r *Registry) Keys() []string {
	out := make([]string, len(r.keyOrder))
	copy(out, r.keyOrder)
	return out
}
