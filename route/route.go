// Package route provides a small application-level navigation stack. The
// library does not prescribe routes; applications map their own screens onto
// the generic kinds below and drive visibility/focus from the top entry.
package route

// Kind identifies the broad category of a route.
type Kind string

const (
	Home    Kind = "home"
	Session Kind = "session"
	Panel   Kind = "panel"
	Dialog  Kind = "dialog"
)

// Route is one navigation target.
type Route struct {
	Kind Kind
	ID   string
}

// Stack is a LIFO navigation stack. The zero value is ready to use.
type Stack struct {
	entries []Route
}

// Push adds r on top of the stack.
func (s *Stack) Push(r Route) {
	s.entries = append(s.entries, r)
}

// Pop removes and returns the top route. It reports false when the stack is
// empty.
func (s *Stack) Pop() (Route, bool) {
	if len(s.entries) == 0 {
		return Route{}, false
	}
	i := len(s.entries) - 1
	r := s.entries[i]
	s.entries = s.entries[:i]
	return r, true
}

// Replace swaps the top route with r, or pushes r when the stack is empty.
func (s *Stack) Replace(r Route) {
	if len(s.entries) == 0 {
		s.entries = append(s.entries, r)
		return
	}
	s.entries[len(s.entries)-1] = r
}

// Top returns the current route without removing it.
func (s *Stack) Top() (Route, bool) {
	if len(s.entries) == 0 {
		return Route{}, false
	}
	return s.entries[len(s.entries)-1], true
}

// Len returns the number of routes on the stack.
func (s *Stack) Len() int {
	return len(s.entries)
}

// All returns a copy of the stack in bottom-to-top order.
func (s *Stack) All() []Route {
	out := make([]Route, len(s.entries))
	copy(out, s.entries)
	return out
}

// Clear empties the stack.
func (s *Stack) Clear() {
	s.entries = nil
}
