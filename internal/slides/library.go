package slides

import (
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Image struct {
	Path         string
	Name         string
	Modified     time.Time
	Created      time.Time
	HasCreatedAt bool
	NameKey      string
}

var imageExtensions = map[string]bool{
	".avif": true, ".bmp": true, ".gif": true, ".heic": true, ".heif": true,
	".jpeg": true, ".jpg": true, ".png": true, ".tif": true, ".tiff": true, ".webp": true,
}

func Scan(folder string) ([]Image, error) {
	if folder == "" {
		return nil, nil
	}
	if err := ValidateFolder(folder); err != nil {
		return nil, err
	}
	walkRoot := folder
	rootInfo, err := os.Lstat(folder)
	if err != nil {
		return nil, err
	}
	if rootInfo.Mode()&os.ModeSymlink != 0 {
		walkRoot, err = filepath.EvalSymlinks(folder)
		if err != nil {
			return nil, err
		}
	}
	images := make([]Image, 0)
	err = filepath.WalkDir(walkRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == walkRoot {
				return walkErr
			}
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !imageExtensions[strings.ToLower(filepath.Ext(entry.Name()))] {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		imagePath := path
		if walkRoot != folder {
			relativePath, err := filepath.Rel(walkRoot, path)
			if err != nil {
				return nil
			}
			imagePath = filepath.Join(folder, relativePath)
		}
		created, hasCreated := birthTime(imagePath)
		images = append(images, Image{
			Path: imagePath, Name: entry.Name(), NameKey: strings.ToLower(entry.Name()), Modified: info.ModTime(),
			Created: created, HasCreatedAt: hasCreated,
		})
		return nil
	})
	return images, err
}

func Order(images []Image, mode string, descending bool, seed uint64) []Image {
	ordered := slices.Clone(images)
	if mode == "random" {
		rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
		rng.Shuffle(len(ordered), func(i, j int) { ordered[i], ordered[j] = ordered[j], ordered[i] })
		return ordered
	}
	slices.SortStableFunc(ordered, func(a, b Image) int {
		var comparison int
		switch mode {
		case "created":
			at, bt := a.Created, b.Created
			if !a.HasCreatedAt {
				at = a.Modified
			}
			if !b.HasCreatedAt {
				bt = b.Modified
			}
			comparison = at.Compare(bt)
		case "modified":
			comparison = a.Modified.Compare(b.Modified)
		default:
			aKey, bKey := a.NameKey, b.NameKey
			if aKey == "" {
				aKey = strings.ToLower(a.Name)
			}
			if bKey == "" {
				bKey = strings.ToLower(b.Name)
			}
			comparison = strings.Compare(aKey, bKey)
		}
		if comparison == 0 {
			comparison = strings.Compare(a.Name, b.Name)
		}
		if descending {
			return -comparison
		}
		return comparison
	})
	return ordered
}

func ValidateFolder(folder string) error {
	info, err := os.Stat(folder)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("selected path is not a directory")
	}
	return nil
}
