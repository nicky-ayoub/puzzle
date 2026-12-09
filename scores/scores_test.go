package scores

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreUpdateAndGet(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), "scores.json"))
	result, personalBest, err := store.Update("/images/one.png", "classic", 4, 4, 20, 45*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !personalBest {
		t.Fatal("first result was not a personal best")
	}
	if result.Moves != 20 || result.Elapsed != 45*time.Second {
		t.Fatalf("Update() result = %+v", result)
	}

	got, ok := store.Get("/images/one.png", "classic", 4, 4)
	if !ok {
		t.Fatal("Get() did not find stored result")
	}
	if got.Moves != 20 || got.Elapsed != 45*time.Second {
		t.Fatalf("Get() = %+v", got)
	}

	_, improved, err := store.Update("/images/one.png", "classic", 4, 4, 18, 50*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !improved {
		t.Fatal("lower move count was not a personal best")
	}
	_, improved, err = store.Update("/images/one.png", "classic", 4, 4, 18, 40*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !improved {
		t.Fatal("lower tie-break time was not a personal best")
	}
	_, improved, err = store.Update("/images/one.png", "classic", 4, 4, 19, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if improved {
		t.Fatal("worse result replaced personal best")
	}
}

func TestStoreHandlesMissingAndCorruptData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	store := New(path)
	if _, ok := store.Get("/missing.png", "slider", 3, 3); ok {
		t.Fatal("missing score data returned a result")
	}

	if err := os.WriteFile(path, []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Get("/missing.png", "slider", 3, 3); ok {
		t.Fatal("corrupt score data returned a result")
	}
	if _, personalBest, err := store.Update("/images/one.png", "slider", 3, 3, 12, 30*time.Second); err != nil {
		t.Fatal(err)
	} else if !personalBest {
		t.Fatal("valid update was rejected after corrupt score data")
	}
}
