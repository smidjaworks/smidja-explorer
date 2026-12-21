package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"reflib/internal/capabilities"
)

// Tool is one tool: its name, whether it writes, what its answers send of
// a file for the sent list, and its description for the client.
type Tool struct {
	Name  string
	Write bool
	Sends []string
	About string
}

// The tools, exactly those of ADR 0028's tables and the capabilities
// capabilities.json gives MCP: ten reads and five writes. A test fails
// when one lacks its row or its capability, or a capability its tool.
var (
	toolInfo = Tool{
		Name: "library_info", Sends: nil,
		About: "The library folders with their file counts, how much of the library the models have read, the tag kinds, what access the owner allows, the limits, and the app's version.",
	}
	toolSearch = Tool{
		Name: "search", Sends: []string{PartFacts, PartTags},
		About: "Files matching a search line, newest first unless sorted otherwise, a page at a time. Each file comes with its path, ref, kind, size, dates, size in pixels and confirmed tags.",
	}
	toolFile = Tool{
		Name: "get_file", Sends: nil, // the parts asked for
		About: "One file, with the parts asked for: confirmed tags, pending suggestions, its description, its colour palette, embedded metadata, where it came from, the owner's note, its place in a sequence, and the files grouped with it.",
	}
	toolThumbnail = Tool{
		Name: "get_thumbnail", Sends: []string{PartThumbnail},
		About: "The stored thumbnail of a file, at most 512 pixels on the long side. Never the file itself.",
	}
	toolTags = Tool{
		Name: "list_tags", Sends: nil,
		About: "The library's tags with their kind, other names, description and how many files carry them; by kind, by the start of a name, or on the files of a search line.",
	}
	toolTag = Tool{
		Name: "get_tag", Sends: nil,
		About: "One tag: its kind, other names, description, series, the tags most often on the same files, and how many suggestions of it wait.",
	}
	toolSimilar = Tool{
		Name: "find_similar", Sends: []string{PartFacts, PartTags},
		About: "The files most like a file, by look (the image similarity model), by palette or by layout.",
	}
	toolSuggestions = Tool{
		Name: "list_suggestions", Sends: []string{PartFacts, PartSuggestions},
		About: "Tags the app's models suggest and the owner has not answered: of one tag, or on the files of a search line, with their confidence.",
	}
	toolStatus = Tool{
		Name: "get_status", Sends: nil,
		About: "The library and its background work: what runs, what is paused and why, and how far each model has read. Use it to tell why a description, a palette or similarity is not ready yet.",
	}
	toolCollections = Tool{
		Name: "list_collections", Sends: nil,
		About: "The owner's collections, Favourites first, with how many files each holds. search takes a collection's name to search only its files.",
	}
	toolAdd = Tool{
		Name: "add_tags", Write: true,
		About: "Puts tags the library already has on files, by name or other name. A name it does not have is refused, with the closest names. One step the owner can undo.",
	}
	toolRemove = Tool{
		Name: "remove_tags", Write: true,
		About: "Takes confirmed tags off files. The tags themselves stay. One step the owner can undo.",
	}
	toolAnswer = Tool{
		Name: "answer_suggestions", Write: true,
		About: "Accepts or rejects a suggested tag on files. One step the owner can undo.",
	}
	toolCollect = Tool{
		Name: "add_to_collection", Write: true,
		About: "Puts files in a collection the owner made, by its name. A name it does not have is refused; only the owner makes collections. One step the owner can undo.",
	}
	toolDescribe = Tool{
		Name: "request_description", Write: true,
		About: "Puts files first in the line of the local description model; get_file gives the description once it is made. Nothing is sent anywhere. Only while a description model is in use.",
	}
)

// Tools are every tool, the reads first, in the order Settings lists them.
var Tools = []Tool{
	toolInfo, toolStatus, toolSearch, toolFile, toolThumbnail, toolTags, toolTag, toolSimilar, toolSuggestions, toolCollections,
	toolAdd, toolRemove, toolAnswer, toolDescribe, toolCollect,
}

// addTools puts every tool on the server, each over the session's guard.
func (s *session) addTools() {
	add(s, toolInfo, func(ctx context.Context, _ NoArgs) (LibraryInfo, error) { return s.lib.Info(ctx) })
	add(s, toolStatus, func(ctx context.Context, _ NoArgs) (StatusAnswer, error) { return s.lib.Status(ctx) })
	add(s, toolSearch, s.lib.Search)
	add(s, toolFile, s.lib.File)
	s.addThumbnail()
	add(s, toolTags, s.lib.Tags)
	add(s, toolTag, s.lib.Tag)
	add(s, toolSimilar, s.lib.Similar)
	add(s, toolSuggestions, s.lib.Suggestions)
	add(s, toolCollections, func(ctx context.Context, _ NoArgs) (Collections, error) { return s.lib.Collections(ctx) })
	add(s, toolAdd, s.lib.AddTags)
	add(s, toolRemove, s.lib.RemoveTags)
	add(s, toolAnswer, s.lib.AnswerSuggestions)
	add(s, toolDescribe, s.lib.RequestDescription)
	add(s, toolCollect, s.lib.AddToCollection)
}

// declared says whether capabilities.json gives MCP the tool; a tool it
// does not is never put on the server.
func declared(t Tool) bool { return capabilities.Allows(capabilities.MCP, t.Name) }

// add puts one tool on the server: its arguments and answer as JSON, run
// through the guard.
func add[In, Out any](s *session, t Tool, call func(context.Context, In) (Out, error)) {
	if !declared(t) {
		return
	}
	def := &sdk.Tool{Name: t.Name, Description: t.About, Annotations: annotations(t)}
	sdk.AddTool(s.server, def, func(ctx context.Context, req *sdk.CallToolRequest, in In) (*sdk.CallToolResult, Out, error) {
		var out Out
		err := s.guard(ctx, t, in, func(ctx context.Context) (any, error) {
			var err error
			out, err = call(ctx, in)
			return out, err
		})
		return nil, out, err
	})
}

// addThumbnail puts get_thumbnail on the server: its answer is a picture.
func (s *session) addThumbnail() {
	t := toolThumbnail
	if !declared(t) {
		return
	}
	def := &sdk.Tool{Name: t.Name, Description: t.About, Annotations: annotations(t)}
	sdk.AddTool(s.server, def, func(ctx context.Context, req *sdk.CallToolRequest, in ThumbnailArgs) (*sdk.CallToolResult, any, error) {
		var pic Picture
		err := s.guard(ctx, t, in, func(ctx context.Context) (any, error) {
			var err error
			pic, err = s.lib.Thumbnail(ctx, in)
			return pic, err
		})
		if err != nil {
			return nil, nil, err
		}
		return &sdk.CallToolResult{Content: []sdk.Content{
			&sdk.ImageContent{MIMEType: pic.MIME, Data: pic.Data},
			&sdk.TextContent{Text: pic.File.Path},
		}}, nil, nil
	})
}

// annotations tell the client which tools only read.
func annotations(t Tool) *sdk.ToolAnnotations {
	no := false
	return &sdk.ToolAnnotations{ReadOnlyHint: !t.Write, DestructiveHint: &no, OpenWorldHint: &no, IdempotentHint: !t.Write}
}
