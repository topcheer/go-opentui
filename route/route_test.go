package route

import "testing"

func TestStackPushPopReplace(t *testing.T) {
	var s Stack
	if _, ok := s.Top(); ok {
		t.Fatal("empty stack has a top")
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("empty stack popped")
	}
	s.Push(Route{Kind: Session, ID: "s1"})
	s.Push(Route{Kind: Panel, ID: "files"})
	s.Push(Route{Kind: Dialog, ID: "palette"})
	if s.Len() != 3 {
		t.Fatalf("len %d", s.Len())
	}
	if top, _ := s.Top(); top.Kind != Dialog || top.ID != "palette" {
		t.Fatalf("top %+v", top)
	}
	if r, ok := s.Pop(); !ok || r.ID != "palette" {
		t.Fatalf("pop %+v %v", r, ok)
	}
	s.Replace(Route{Kind: Session, ID: "s2"})
	if top, _ := s.Top(); top.Kind != Session || top.ID != "s2" {
		t.Fatalf("top after replace %+v", top)
	}
	all := s.All()
	if len(all) != 2 || all[0].Kind != Session || all[1].ID != "s2" {
		t.Fatalf("all %+v", all)
	}
	all[0].ID = "mutated"
	if s.All()[0].ID != "s1" {
		t.Fatal("All must return a copy")
	}
	s.Clear()
	if s.Len() != 0 {
		t.Fatalf("len after clear %d", s.Len())
	}
	s.Replace(Route{Kind: Home})
	if top, _ := s.Top(); top.Kind != Home {
		t.Fatalf("replace on empty %+v", top)
	}
}
