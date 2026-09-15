package functions

import "fmt"

var bannerFiles = map[string]string{
	"standard":   "art/standard.txt",
	"shadow":     "art/shadow.txt",
	"thinkertoy": "art/thinkertoy.txt",
}

var Banners = map[string][]string{}

func LoadBanners() error {
	for name, path := range bannerFiles {
		lines, err := loadBanner(path)
		if err != nil {
			return fmt.Errorf("loading banner %q: %w", name, err)
		}
		Banners[name] = lines
	}
	return nil
}
