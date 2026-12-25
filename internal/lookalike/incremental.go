package lookalike

import (
	"cmp"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// State is the cells and neighbour lists as stored, for the work between
// two full builds (ADR 0047 §7): a new file finds its cell and its
// neighbours, and the neighbours that hold a less similar 10th take it in;
// a file gone leaves the lists that name it.
type State struct {
	centres [][]float32
	lists   map[c.FileID]c.Neighbours
	members map[int][]c.FileID // by cell, the files in it
	changed map[c.FileID]bool
}

// Restore is the state of stored centres and lists.
func Restore(centres [][]float32, lists []c.Neighbours) *State {
	s := &State{centres: centres, lists: make(map[c.FileID]c.Neighbours, len(lists)), members: map[int][]c.FileID{}, changed: map[c.FileID]bool{}}
	for _, n := range lists {
		s.lists[n.File] = n
		s.members[n.Cell] = append(s.members[n.Cell], n.File)
	}
	for cell := range s.members {
		slices.Sort(s.members[cell])
	}
	return s
}

// Has reports whether the file has a list.
func (s *State) Has(file c.FileID) bool { _, ok := s.lists[file]; return ok }

// Lists are every list, by file ID.
func (s *State) Lists() []c.Neighbours { return sortedLists(s.lists) }

// Changed are the lists made or changed since Restore, by file ID: what
// is written back.
func (s *State) Changed() []c.Neighbours {
	out := []c.Neighbours{}
	for f := range s.changed {
		if n, ok := s.lists[f]; ok {
			out = append(out, n)
		}
	}
	slices.SortFunc(out, func(a, b c.Neighbours) int { return cmp.Compare(a.File, b.File) })
	return out
}

// Add finds a file's cell and neighbours among the points of the cells
// nearest it, and gives it to each neighbour whose list is short or holds
// a less similar 10th. A file with a list already is placed again. False
// when the file is not among the points or there are no cells.
func (s *State) Add(p *Points, file c.FileID) bool {
	k, ok := p.at[file]
	if !ok || len(s.centres) == 0 {
		return false
	}
	s.drop(file)
	cells := nearestCells(p.vecs[k], s.centres, NearCells)
	q := p.wide(k)
	top := conv.NewTopN(K, nearer)
	for _, cell := range cells {
		for _, f := range s.members[cell] {
			if o, ok := p.at[f]; ok {
				top.Push(c.Neighbour{File: f, Similarity: vectors.Dot(p.vecs[o], q)})
			}
		}
	}
	list := top.Sorted()
	s.put(c.Neighbours{File: file, Cell: cells[0], List: list})
	for _, n := range list {
		s.offer(n.File, c.Neighbour{File: file, Similarity: n.Similarity})
	}
	return true
}

// put stores a file's list and its place in its cell.
func (s *State) put(n c.Neighbours) {
	s.lists[n.File] = n
	at, _ := slices.BinarySearch(s.members[n.Cell], n.File)
	s.members[n.Cell] = slices.Insert(s.members[n.Cell], at, n.File)
	s.changed[n.File] = true
}

// offer gives a file a new neighbour, kept when the list is short or the
// new one is nearer than its last.
func (s *State) offer(file c.FileID, n c.Neighbour) {
	own, ok := s.lists[file]
	if !ok {
		return
	}
	top := conv.NewTopN(K, nearer)
	for _, x := range own.List {
		if x.File != n.File {
			top.Push(x)
		}
	}
	top.Push(n)
	next := top.Sorted()
	if slices.Equal(next, own.List) {
		return
	}
	own.List = next
	s.lists[file] = own
	s.changed[file] = true
}

// drop takes a file's own list and its place in its cell away.
func (s *State) drop(file c.FileID) {
	own, ok := s.lists[file]
	if !ok {
		return
	}
	delete(s.lists, file)
	s.members[own.Cell] = slices.DeleteFunc(s.members[own.Cell], func(f c.FileID) bool { return f == file })
}

// Prune takes the files keep refuses out: their own lists, and their
// entries in the lists of the others, which are left shorter. A file with
// no list of its own (its vector was put again since) leaves the others'
// too: they hold its similarity to the vector before; Add places it again.
func (s *State) Prune(keep func(c.FileID) bool) {
	for f := range s.lists {
		if !keep(f) {
			s.drop(f)
		}
	}
	for f, own := range s.lists {
		next := slices.DeleteFunc(slices.Clone(own.List), func(n c.Neighbour) bool { return !keep(n.File) || !s.Has(n.File) })
		if len(next) != len(own.List) {
			own.List = next
			s.lists[f] = own
			s.changed[f] = true
		}
	}
}
