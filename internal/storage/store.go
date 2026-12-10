package storage

import "go-users/internal/domain"

type Store map[string]domain.User

func Open() Store { return Store{} }
func (s Store) All() []domain.User {
	rows := []domain.User{}
	for _, v := range s {
		rows = append(rows, v)
	}
	return rows
}
func (s Store) Get(id string) (domain.User, bool) { v, ok := s[id]; return v, ok }
func (s Store) Put(v domain.User) error           { s[v.ID] = v; return nil }
func (s Store) Delete(id string) error            { delete(s, id); return nil }
