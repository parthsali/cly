package indexing

import (
	"errors"
)

type Document struct {
	ID    string
	Text  string
	Vector []float64
	Meta  map[string]string
}


type Index interface {
	Add(docs []Document) error
	Search(query []float64, topK int) ([]Document, error)
	Delete(id string) error
	List() ([]Document, error)
}


type MemoryIndex struct {
	data []Document
}

func NewMemoryIndex() *MemoryIndex {
	return &MemoryIndex{
		data: make([]Document, 0),
	}
}

func (m *MemoryIndex) Add(docs []Document) error {
	m.data = append(m.data, docs...)
	return nil
}

func (m *MemoryIndex) Search(query []float64, topK int) ([]Document, error) {
	if len(m.data) == 0 {
		return nil, errors.New("index is empty")
	}

	
	scores := make([]struct {
		doc   Document
		score float64
	}, len(m.data))

	for i, d := range m.data {
		sim := cosineSimilarity(query, d.Vector)
		scores[i] = struct {
			doc   Document
			score float64
		}{d, sim}
	}

	// simple topK selection
	results := topKDocs(scores, topK)

	return results, nil
}

func (m *MemoryIndex) Delete(id string) error {
	newData := make([]Document, 0)
	for _, d := range m.data {
		if d.ID != id {
			newData = append(newData, d)
		}
	}
	m.data = newData
	return nil
}

func (m *MemoryIndex) List() ([]Document, error) {
	return m.data, nil
}
