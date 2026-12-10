package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// drawn are the elements NSGo's SVG reader draws or reads. A document with any other element would lose part of its drawing without an error, so checkDrawn rejects it.
var drawn = map[string]bool{
	"svg": true, "g": true, "a": true, "switch": true, "use": true, "symbol": true, "defs": true,
	"path": true, "rect": true, "circle": true, "ellipse": true, "line": true, "polyline": true, "polygon": true,
	"clipPath": true, "linearGradient": true, "radialGradient": true, "stop": true, "marker": true,
	"title": true, "desc": true, "metadata": true,
}

// checkDrawn reports the first element of doc that NSGo does not draw.
func checkDrawn(doc string) error {
	d := xml.NewDecoder(strings.NewReader(doc))
	for {
		tok, err := d.RawToken()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if t, ok := tok.(xml.StartElement); ok {
			name := t.Name.Local
			if t.Name.Space != "" {
				name = t.Name.Space + ":" + name
			}
			if !drawn[name] {
				return fmt.Errorf("NSGo does not draw <%s>", name)
			}
		}
	}
}
