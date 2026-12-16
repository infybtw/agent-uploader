package store

import (
	"os"
	"strings"
	"testing"
)

func TestStoreSaveListGetDelete(t *testing.T) {
	dir := t.TempDir()

	st, err := New(dir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	rec, err := st.Save("../decks/Презентация Q4.pptx", "", "Quarterly deck", []string{"deck, work", "work"}, strings.NewReader("hello pptx"))
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if rec.Name != "Презентация Q4.pptx" {
		t.Fatalf("expected sanitized filename, got %q", rec.Name)
	}
	if rec.Size != 10 {
		t.Fatalf("expected size 10, got %d", rec.Size)
	}
	if len(rec.Tags) != 2 {
		t.Fatalf("expected 2 deduplicated tags, got %v", rec.Tags)
	}

	// Reload from disk to verify persistence
	st2, err := New(dir)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	list := st2.List("презентация", "deck")
	if len(list) != 1 || list[0].ID != rec.ID {
		t.Fatalf("expected 1 matching record after reload, got %+v", list)
	}

	if err := st2.Delete(rec.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if _, err := os.Stat(st2.FilePath(rec.ID)); !os.IsNotExist(err) {
		t.Fatalf("expected file on disk to be removed")
	}
}
