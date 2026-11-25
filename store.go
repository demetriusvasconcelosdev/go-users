package main

type Store map[string]Record

func open() Store { return Store{} }
func (s Store) All() []Record {
	rows := []Record{}
	for _, v := range s {
		rows = append(rows, v)
	}
	return rows
}
func (s Store) Get(id string) (Record, bool) { v, ok := s[id]; return v, ok }
func (s Store) Put(v Record) error           { s[v.ID] = v; return nil }
func (s Store) Delete(id string) error       { delete(s, id); return nil }
