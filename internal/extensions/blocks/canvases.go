package blocks

// Canvases are the canvas blocks of checked blocks, also those in a section
// or a card, in order: the place that keeps the view says where each is
// served from (Canvas.Src) and takes an inline one's html out of what the
// window is handed.
func Canvases(bs []Block) []*Canvas {
	var out []*Canvas
	for _, b := range bs {
		switch v := b.(type) {
		case *Canvas:
			out = append(out, v)
		case *Section:
			out = append(out, Canvases(v.Blocks)...)
		case *Card:
			out = append(out, Canvases(v.Blocks)...)
		}
	}
	return out
}
