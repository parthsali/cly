package vect

import (
	"fmt"
	"sync"

	faiss "github.com/DataIntelligenceCrew/go-faiss"
	"github.com/parthsali/cly/internal/indexing"
)

// FaissIndex is a simple wrapper around a FAISS index.
// It maps Faiss internal integer labels -> indexing.Document
type FaissIndex struct {
	idx    faiss.Index           // Faiss index object (go-faiss Index abstraction)
	dim    int
	mu     sync.Mutex
	idMap  map[int64]indexing.Document // Map Faiss label -> Document
	nextID int64
}

// NewFaissIndex creates a new flat FAISS index.
// dim is the embedding dimensionality (e.g. 768 for many embeddings).
// useInnerProduct: true => inner product (good for cosine after normalization), false => L2.
func NewFaissIndex(dim int, useInnerProduct bool) (*FaissIndex, error) {
	var idx faiss.Index
	var err error
	if useInnerProduct {
		// inner product index (IndexFlatIP)
		var idxFlat *faiss.IndexFlat
		idxFlat, err = faiss.NewIndexFlatIP(dim)
		if err != nil {
			return nil, fmt.Errorf("faiss NewIndexFlatIP: %w", err)
		}
		idx = idxFlat.Index // underlying Index interface
	} else {
		var idxFlat *faiss.IndexFlat
		idxFlat, err = faiss.NewIndexFlatL2(dim)
		if err != nil {
			return nil, fmt.Errorf("faiss NewIndexFlatL2: %w", err)
		}
		idx = idxFlat.Index
	}

	return &FaissIndex{
		idx:    idx,
		dim:    dim,
		idMap:  make(map[int64]indexing.Document),
		nextID: 1,
	}, nil
}

// Add adds documents (with vectors) to the Faiss index.
// Each Document.Vector must be length dim.
func (f *FaissIndex) Add(docs []indexing.Document) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(docs) == 0 {
		return nil
	}

	// Flatten vectors into []float32 for faiss
	vecs := make([]float32, 0, len(docs)*f.dim)
	ids := make([]int64, 0, len(docs))

	for _, d := range docs {
		if len(d.Vector) != f.dim {
			return fmt.Errorf("vector dim mismatch: got %d, want %d (doc %s)", len(d.Vector), f.dim, d.ID)
		}
		for _, x := range d.Vector {
			vecs = append(vecs, float32(x))
		}
		id := f.nextID
		f.nextID++
		ids = append(ids, id)
		// store mapping now — we use this to map labels -> Document on search
		f.idMap[id] = d
	}

	// Add vectors + ids to FAISS
	// AddWithIDs expects []float32 and []int64 labels
	if err := f.idx.AddWithIDs(vecs, ids); err != nil {
		// roll back idMap entries on failure
		for _, id := range ids {
			delete(f.idMap, id)
		}
		return fmt.Errorf("faiss add: %w", err)
	}

	return nil
}

// Search returns topK documents nearest to query vector.
// It maps Faiss labels back to indexing.Document using idMap.
func (f *FaissIndex) Search(query []float64, topK int) ([]indexing.Document, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(query) != f.dim {
		return nil, fmt.Errorf("query dim mismatch: got %d want %d", len(query), f.dim)
	}

	// convert query to float32
	q := make([]float32, len(query))
	for i := range query {
		q[i] = float32(query[i])
	}

	// Run search; Search returns distances & labels
	distances, labels, err := f.idx.Search(q, int64(topK))
	if err != nil {
		return nil, fmt.Errorf("faiss search: %w", err)
	}

	// labels is a 2D result for N queries; but go-faiss returns flattened labels for a single query in labels (check library docs)
	// We'll handle the most common case (single query).
	out := make([]indexing.Document, 0, len(labels))
	for _, lbl := range labels {
		// skip invalid label
		if lbl == -1 {
			continue
		}
		if doc, ok := f.idMap[lbl]; ok {
			out = append(out, doc)
		}
		// else: label present in faiss index but not in idMap (deleted/tombstoned) — skip
		_ = distances // distances available if you want to return scores
	}
	return out, nil
}

// Delete removes a doc mapping from the idMap (tombstone).
// Note: most Faiss indexes do not support efficient arbitrary deletion.
// This removes mapping so Search won't return the doc, but the underlying vector may still occupy Faiss storage.
func (f *FaissIndex) Delete(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	// find map entry by value (linear); for more scale keep reverse map id->label
	for lbl, doc := range f.idMap {
		if doc.ID == id {
			delete(f.idMap, lbl)
			return nil
		}
	}
	return fmt.Errorf("id not found")
}

// List returns all currently mapped documents (not the raw Faiss vectors)
func (f *FaissIndex) List() ([]indexing.Document, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]indexing.Document, 0, len(f.idMap))
	for _, d := range f.idMap {
		out = append(out, d)
	}
	return out, nil
}

// Save writes the Faiss index to a file (faiss native format).
// path example: "./myfaiss.index"
func (f *FaissIndex) Save(path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := faiss.WriteIndex(f.idx, path); err != nil {
		return fmt.Errorf("faiss write index: %w", err)
	}
	return nil
}

// Close frees resources. Call when shutting down.
func (f *FaissIndex) Close() error {
	return nil
}
