package exchanges

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"

	c "reflib/internal/contracts"
)

// saveUnmatched writes the list of the files not matched as text, one a
// line: the path below its root, its size, why, and what it carried. It
// goes where the owner picked, through Files.CreateNew (ADR 0050): a file
// there already is never emptied or replaced, and a list that could not be
// written whole leaves nothing.
func (k *Exchanges) saveUnmatched(ctx context.Context, path string) error {
	files, err := k.unmatched(0)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errNoUnmatched()
	}
	out, err := k.Files.CreateNew(ctx, path)
	if err != nil {
		return ListUnwritten(path, err)
	}
	if err := writeUnmatched(out, files); err != nil {
		out.Abandon()
		return ListUnwritten(path, err)
	}
	if err := out.Commit(); err != nil {
		return ListUnwritten(path, err)
	}
	return nil
}

// writeUnmatched writes the lines of the list.
func writeUnmatched(to io.Writer, files []api.UnmatchedFile) error {
	w := bufio.NewWriter(to)
	for _, f := range files {
		if _, err := fmt.Fprintf(w, "%s\t%d\t%s\ttags=%d\tnote=%t\tcollections=%s\r\n",
			f.Path, f.Size, f.Reason, f.Tags, f.Note, strings.Join(f.Collections, ",")); err != nil {
			return err
		}
	}
	return w.Flush()
}

// ListUnwritten is a write of the list that failed: a name taken is said
// as the export says it.
func ListUnwritten(path string, err error) error {
	if errors.Is(err, c.ErrNameTaken) {
		return apierr.NameTaken(filepath.Base(path))
	}
	if refused, ok := apierr.AuditRefused(err); ok {
		return refused
	}
	return apierr.New(api.APIFileSystem, api.ReasonListUnwritten, "Could not write the list: "+err.Error(),
		map[string]string{api.ValuePath: path, api.ValueDetail: err.Error()})
}
