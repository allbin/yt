package youtrack

import (
	"fmt"
	"strings"
)

// A card's colour is stored as colorId: the index, as a string, of a swatch
// in YouTrack's field-colour palette (the one issue field values use). The
// web app's colour picker is a grid of seven hues by five shades whose
// lightest grey swatch means no colour; the server takes any string, so yt
// checks names here. Note, text, issue and article cards show a colour;
// images and widgets do not.

// cardColor is one swatch of the whiteboard colour picker: yt's name for it
// and the API's colorId.
type cardColor struct{ name, id string }

// cardColors lists the picker's swatches by hue, light to dark, with their
// light-theme background. The names are yt's own: YouTrack shows the
// swatches without names.
var cardColors = []cardColor{
	{"light-gray", "27"}, // #C9CCD6
	{"gray", "30"},       // #818594
	{"dark-gray", "31"},  // #494B57
	{"black", "35"},      // #27282E

	{"pale-green", "17"},  // #C0E3C8
	{"light-green", "14"}, // #89C398
	{"green", "10"},       // #208A3C
	{"dark-green", "3"},   // #1F8039
	{"deep-green", "32"},  // #1A5B2C

	{"pale-teal", "15"},  // #B6E5E7
	{"light-teal", "24"}, // #7BCCCF
	{"teal", "28"},       // #039BA1
	{"dark-teal", "7"},   // #068287
	{"deep-teal", "33"},  // #096A6E

	{"pale-blue", "21"},  // #D0DFFC
	{"light-blue", "25"}, // #A2BEF8
	{"blue", "29"},       // #3574F0
	{"dark-blue", "4"},   // #315FBD
	{"deep-blue", "6"},   // #27498A

	{"pale-pink", "22"},  // #FCC3E2
	{"light-pink", "19"}, // #F477BD
	{"pink", "12"},       // #E20F86
	{"dark-pink", "9"},   // #C01173
	{"deep-pink", "5"},   // #8B0D55

	{"yellow", "18"},  // #FED277
	{"amber", "13"},   // #FFAF0F
	{"orange", "11"},  // #E56D17
	{"red", "20"},     // #DB3B4B
	{"dark-red", "8"}, // #932530

	{"beige", "23"},      // #EBDCAB
	{"sand", "26"},       // #DBC482
	{"rust", "2"},        // #B95716
	{"brown", "1"},       // #893E13
	{"dark-brown", "34"}, // #5D431D
}

// noColor is the name that clears a card's colour, as "" does.
const noColor = "none"

// CardColorID returns the colorId for a colour name, ignoring case. "" and
// "none" give "": no colour.
func CardColorID(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.EqualFold(name, noColor) {
		return "", nil
	}
	for _, c := range cardColors {
		if strings.EqualFold(c.name, name) {
			return c.id, nil
		}
	}
	names := make([]string, len(cardColors))
	for i, c := range cardColors {
		names[i] = c.name
	}
	return "", fmt.Errorf("no card colour %q; allowed: %s, or %s", name, strings.Join(names, ", "), noColor)
}

// cardColorName names a colorId read from the API. An id the picker does not
// offer keeps the API's value, so it still shows.
func cardColorName(id string) string {
	for _, c := range cardColors {
		if c.id == id {
			return c.name
		}
	}
	return id
}
