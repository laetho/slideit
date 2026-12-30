package slides

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanFiltersImages(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested", "deeper")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.JPG", "notes.txt", filepath.Join("nested", "two.png"), filepath.Join("nested", "notes.gif.txt"), filepath.Join("nested", "deeper", "three.WeBp")} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	images, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 3 {
		t.Fatalf("got %d images, want 3", len(images))
	}
	want := map[string]bool{
		filepath.Join(dir, "one.JPG"):                        true,
		filepath.Join(dir, "nested", "two.png"):              true,
		filepath.Join(dir, "nested", "deeper", "three.WeBp"): true,
	}
	for _, image := range images {
		if !want[image.Path] {
			t.Errorf("unexpected image %q", image.Path)
		}
		delete(want, image.Path)
	}
	if len(want) != 0 {
		t.Errorf("missing images: %v", want)
	}
}

func TestScanDoesNotFollowDirectorySymlinks(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "outside.jpg"), []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}

	images, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 0 {
		t.Fatalf("got %d images through directory symlink, want 0", len(images))
	}
}

func TestScanFollowsSymlinkedRoot(t *testing.T) {
	target := t.TempDir()
	nested := filepath.Join(target, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "image.jpg"), []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "pictures")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	images, err := Scan(link)
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 1 {
		t.Fatalf("got %d images, want 1", len(images))
	}
	want := filepath.Join(link, "nested", "image.jpg")
	if images[0].Path != want {
		t.Fatalf("image path = %q, want %q", images[0].Path, want)
	}
}

func TestScanReturnsRootError(t *testing.T) {
	_, err := Scan(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("Scan returned no error for missing root")
	}
}

func TestOrderByNameAndCreatedFallback(t *testing.T) {
	now := time.Now()
	images := []Image{
		{Name: "z.jpg", Modified: now.Add(-time.Hour)},
		{Name: "A.jpg", Modified: now},
	}
	byName := Order(images, "name", false, 1)
	if byName[0].Name != "A.jpg" {
		t.Fatalf("first by name = %s", byName[0].Name)
	}
	byCreated := Order(images, "created", false, 1)
	if byCreated[0].Name != "z.jpg" {
		t.Fatalf("creation fallback did not use modified time")
	}
}

func TestRandomOrderIsStableForSeed(t *testing.T) {
	images := []Image{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}
	first := Order(images, "random", false, 42)
	second := Order(images, "random", false, 42)
	for i := range first {
		if first[i].Name != second[i].Name {
			t.Fatal("shuffle is not stable")
		}
	}
}
