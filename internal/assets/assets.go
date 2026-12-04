// Package assets embeds the artwork the launcher animates: the two hands and
// one logo per application. Everything is a plain PNG so it can be swapped
// without touching code (see also config "logo" overrides).
package assets

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

//go:embed logos/*.png hands/*.png
var files embed.FS

func decode(data []byte) (image.Image, error) {
	return png.Decode(bytes.NewReader(data))
}

// Hand returns the left or right hand image.
func Hand(side string) (image.Image, error) {
	data, err := files.ReadFile("hands/" + side + ".png")
	if err != nil {
		return nil, err
	}
	return decode(data)
}

// Logo returns the embedded logo called name, or the PNG at name if it is a
// file path (custom logos from the config).
func Logo(name string) (image.Image, error) {
	if strings.ContainsAny(name, `/\`) || strings.HasSuffix(strings.ToLower(name), ".png") {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		return decode(data)
	}
	data, err := files.ReadFile(path.Join("logos", name+".png"))
	if err != nil {
		return nil, fmt.Errorf("no embedded logo %q", name)
	}
	return decode(data)
}

// LogoPNG returns the raw PNG bytes of an embedded logo (used to build icons).
func LogoPNG(name string) ([]byte, error) {
	return files.ReadFile(path.Join("logos", name+".png"))
}

// Logos lists the embedded logo names.
func Logos() []string {
	entries, _ := fs.ReadDir(files, "logos")
	var names []string
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), ".png"))
	}
	sort.Strings(names)
	return names
}
