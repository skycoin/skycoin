// Package explorerui src/explorerui/site.go c3-ui-explorer
package explorerui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/skycoin/skycoin/src/ui2"
)

// Brand is the coin specific text and links around every page. brand.json
// in an override folder sets them, and a field it leaves out keeps the
// Skycoin value. An empty link or contact hides it.
type Brand struct {
	// Name is the logo's alt text.
	Name string `json:"name"`
	// Home is where the header logo links to.
	Home string `json:"home"`
	// Menu replaces the site menu of the header and footer.
	Menu     []MenuItem `json:"menu"`
	GitHub   string     `json:"github"`
	Telegram string     `json:"telegram"`
	// Copyright follows the © in the footer.
	Copyright string `json:"copyright"`
	// Contact is the email address in the footer.
	Contact string `json:"contact"`
	// Card is the static file used as the link preview image. Empty shows
	// img/og-skycoin.png for Skycoin and no image for other coins.
	Card string `json:"card"`
}

var brandSkycoin = Brand{
	Name:      "Skycoin",
	Home:      "https://www.skycoin.com/",
	GitHub:    "https://github.com/skycoin/skycoin",
	Telegram:  "https://t.me/Skycoin",
	Copyright: "skycoin.com",
	Contact:   "contact@skycoin.com",
}

// Site is the files and brand a Handler serves. The zero Options use the
// embedded Skycoin site.
type Site struct {
	assets  *ui2.Assets
	catalog *ui2.Catalog
	// files holds search.xml.
	files fs.FS
	brand Brand
}

var siteEmbedded = &Site{
	assets:  ui2.NewAssets(sub(embedded, "static"), ui2.StaticFS()),
	catalog: ui2.NewCatalog(sub(embedded, "i18n"), Langs),
	files:   embedded,
	brand:   brandSkycoin,
}

// SiteLoad is the embedded site with the files in override taking the place
// of the embedded file at the same path: static/<name>, search.xml and
// i18n/<lang>.json, whose keys are merged over the embedded ones. brand.json
// sets the Brand. A file that does not parse is an error here, not when a
// page is served.
func SiteLoad(override fs.FS) (*Site, error) {
	if _, err := fs.ReadDir(override, "."); err != nil {
		return nil, err
	}
	s := &Site{
		assets: ui2.NewAssets(sub(override, "static"), sub(embedded, "static"), ui2.StaticFS()),
		files:  ui2.NewAssets(override, embedded),
		brand:  brandSkycoin,
	}
	if b, err := fs.ReadFile(override, "brand.json"); err == nil {
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if err := d.Decode(&s.brand); err != nil {
			return nil, fmt.Errorf("brand.json: %w", err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	i18n := fstest.MapFS{}
	for _, l := range Langs {
		name := l.Code + ".json"
		m := siteEmbedded.catalog.Load(l.Code)
		b, err := fs.ReadFile(override, "i18n/"+name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		merged := map[string]string{}
		if err := json.Unmarshal(b, &merged); err != nil {
			return nil, fmt.Errorf("i18n/%s: %w", name, err)
		}
		for k, v := range m {
			if _, ok := merged[k]; !ok {
				merged[k] = v
			}
		}
		if b, err = json.Marshal(merged); err != nil {
			return nil, err
		}
		i18n[name] = &fstest.MapFile{Data: b}
	}
	s.catalog = ui2.NewCatalog(ui2.NewAssets(i18n, sub(embedded, "i18n")), Langs)
	return s, nil
}
