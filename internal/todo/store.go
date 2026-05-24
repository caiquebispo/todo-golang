package todo

import (
	"errors"
	"time"
)

type Store struct {
	todos  map[int]Todo
	nextID int
}

func NewStore() *Store {

	return &Store{
		todos:  make(map[int]Todo),
		nextID: 1,
	}
}

var ErrNotFound = errors.New("todo não encontrado")

func (s *Store) Create(title string) Todo {

	todo := Todo{
		ID:        s.nextID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}

	s.todos[todo.ID] = todo
	s.nextID++
	return todo
}

func (s *Store) Get(id int) (Todo, error) {

	result, ok := s.todos[id]

	if !ok {
		return Todo{}, ErrNotFound
	}

	return result, nil
}
func (s *Store) List() []Todo {

	lista := make([]Todo, 0)

	for _, v := range s.todos {

		lista = append(lista, v)
	}
	return lista
}
func (s *Store) Delete(id int) error {

	_, ok := s.todos[id]

	if !ok {
		return ErrNotFound
	}
	delete(s.todos, id)
	return nil

}
func (s *Store) Update(id int, title string, done bool) (Todo, error) {

	todo, ok := s.todos[id]

	if !ok {
		return Todo{}, ErrNotFound
	}

	todo.Title = title
	todo.Done = done

	s.todos[todo.ID] = todo
	return todo, nil
}
