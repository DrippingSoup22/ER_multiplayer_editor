// Command iconpack writes the reward catalog's item icons into internal/icons/png.
//
// The icons are SaveForge's (GPLv3), as shipped by the merchant editor:
//
//	go run ./tools/iconpack -items <items.json> -icons <icons folder>
//
// Each catalog item is matched to an icon by id (SaveForge lists a goods as
// 0x40000000 + id and an arrow or bolt by its raw weapon id), else by exact name,
// and downscaled to 96x96.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/icons"
	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/rewards"
)

const (
	goodsBase = 0x40000000
	iconSize  = 96
)

type item struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	IconPath string `json:"iconPath"`
}

func main() {
	itemsPath := flag.String("items", "", "SaveForge items.json")
	iconsDir := flag.String("icons", "", "folder the iconPath values are relative to")
	catalog := flag.String("catalog", "internal/rewards/catalog.csv", "the reward catalog")
	out := flag.String("out", "internal/icons/png", "output folder")
	flag.Parse()
	if *itemsPath == "" || *iconsDir == "" {
		log.Fatal("both -items and -icons are required")
	}
	if err := run(*itemsPath, *iconsDir, *catalog, *out); err != nil {
		log.Fatal(err)
	}
}

func run(itemsPath, iconsDir, catalogPath, out string) error {
	raw, err := os.ReadFile(itemsPath)
	if err != nil {
		return err
	}
	var items []item
	if err := json.Unmarshal(raw, &items); err != nil {
		return err
	}
	byID, byName := map[int64]string{}, map[string]string{}
	for _, it := range items {
		byID[it.ID] = it.IconPath
		byName[it.Name] = it.IconPath
	}

	f, err := os.Open(catalogPath)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	var missing []string
	for _, r := range rows[1:] {
		var id int64
		if _, err := fmt.Sscan(r[0], &id); err != nil {
			return fmt.Errorf("catalog row %q: %w", r, err)
		}
		weapon := r[4] == "2" // the catalog's category column
		saveForgeID := goodsBase + id
		if weapon {
			saveForgeID = id
		}
		path, ok := byID[saveForgeID]
		if !ok {
			path, ok = byName[r[1]]
		}
		if !ok {
			missing = append(missing, fmt.Sprintf("%d %s", id, r[1]))
			continue
		}
		if err := shrink(filepath.Join(iconsDir, filepath.FromSlash(path)), filepath.Join(out, icons.File(rewards.Key{ID: int32(id), Weapon: weapon}))); err != nil {
			return err
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no icon for:\n%s", strings.Join(missing, "\n"))
	}
	return nil
}

// shrink writes src as an iconSize x iconSize PNG.
func shrink(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	img, err := png.Decode(in)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	small := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	draw.CatmullRom.Scale(small, small.Bounds(), img, img.Bounds(), draw.Over, nil)
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := png.Encode(f, small); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
