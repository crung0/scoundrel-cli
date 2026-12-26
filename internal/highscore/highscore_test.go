package highscore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSubmit(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "nested", "highscore.json"))

	if _, ok, err := s.Load(); ok || err != nil {
		t.Fatalf("Load() on a new store: ok = %v, err = %v; want false, nil", ok, err)
	}

	steps := []struct {
		score    int
		wantBest int
		wantNew  bool
	}{
		{-22, -22, true}, // the first score is always a high score, even a negative one
		{-30, -22, false},
		{15, 15, true},
		{15, 15, false}, // a tie doesn't count as beating it
		{27, 27, true},
	}
	for _, st := range steps {
		best, isNew, err := s.Submit(st.score)
		if err != nil || best != st.wantBest || isNew != st.wantNew {
			t.Fatalf("Submit(%d) = %d, %v, %v; want %d, %v, nil", st.score, best, isNew, err, st.wantBest, st.wantNew)
		}
	}

	// A fresh store on the same file sees the saved score.
	if score, ok, err := New(s.path).Load(); score != 27 || !ok || err != nil {
		t.Fatalf("Load() = %d, %v, %v; want 27, true, nil", score, ok, err)
	}
}

func TestLoadCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "highscore.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := New(path).Submit(10); err == nil {
		t.Fatal("Submit over a corrupt file: want an error")
	}
	// The corrupt file is left alone rather than overwritten.
	if data, _ := os.ReadFile(path); string(data) != "not json" {
		t.Fatalf("file changed to %q", data)
	}
}
