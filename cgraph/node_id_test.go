package cgraph

import "testing"

func TestCreateNodeByIDReportsFailure(t *testing.T) {
	g, err := Open("test", Directed, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()

	const id ID = 123
	if n, err := g.NodeByID(id); err != nil || n != nil {
		t.Fatalf("lookup before creation: node=%v err=%v", n, err)
	}
	n, err := g.CreateNodeByID(id)
	if n == nil && err == nil {
		t.Fatal("CreateNodeByID returned neither a node nor an error")
	}
}

func TestCreateNodeByExistingID(t *testing.T) {
	g, err := Open("test", Directed, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	original, err := g.CreateNodeByName("existing")
	if err != nil {
		t.Fatal(err)
	}
	id := original.Base().Tag().ID()
	n, err := g.CreateNodeByID(id)
	if err != nil || n == nil || n.Base().Tag().ID() != id {
		t.Fatalf("create by existing ID %d: node=%v err=%v", id, n, err)
	}
}
