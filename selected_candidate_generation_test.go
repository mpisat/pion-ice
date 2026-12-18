package ice

import "testing"

func TestSelectedCandidatePairGeneration(t *testing.T) {
	makeHost := func(port int) Candidate {
		t.Helper()
		candidate, err := NewCandidateHost(&CandidateHostConfig{
			Network: "udp", Address: "127.0.0.1", Port: port, Component: ComponentRTP,
		})
		if err != nil {
			t.Fatal(err)
		}
		return candidate
	}
	local := makeHost(15100)
	a := newCandidatePair(local, makeHost(15101), true)
	alsoA := newCandidatePair(local, makeHost(15101), true)
	b := newCandidatePair(local, makeHost(15102), true)
	var agent Agent
	for _, row := range []struct {
		pair       *CandidatePair
		generation uint64
	}{
		{nil, 0}, {a, 1}, {alsoA, 1}, {b, 2}, {a, 3},
		{nil, 4}, {nil, 4}, {a, 5},
	} {
		agent.publishSelectedPair(row.pair)
		got, selected := agent.SelectedCandidatePairGeneration()
		if got != row.generation || selected != (row.pair != nil) || agent.getSelectedPair() != row.pair {
			t.Fatalf("want generation %d and pair %p, got generation %d, selected %t and pair %p",
				row.generation, row.pair, got, selected, agent.getSelectedPair())
		}
	}
}

// A closed agent has no selected pair, and closing ends the path it had.
func TestSelectedCandidatePairGenerationAfterClose(t *testing.T) {
	aConn, _ := pipe(t, nil)
	generation, selected := aConn.agent.SelectedCandidatePairGeneration()
	if !selected || generation == 0 {
		t.Fatalf("connected agent: generation %d, selected %t", generation, selected)
	}
	if err := aConn.agent.Close(); err != nil {
		t.Fatal(err)
	}
	closed, selected := aConn.agent.SelectedCandidatePairGeneration()
	if selected || closed != generation+1 || aConn.agent.getSelectedPair() != nil {
		t.Fatalf("closed agent: generation %d (was %d), selected %t, pair %v", closed, generation, selected, aConn.agent.getSelectedPair())
	}
}
