package main

import (
	"log"
	"net/http"
	"todo-golang/internal/todo"
)

func main() {

	store := todo.NewStore()
	handler := todo.NewHandler(store)

	store.Create("Ir ao Mercado")
	store.Create("Ler o Livro de Go")
	store.Create("Comprar Ações")

	addr := ":8003"
	log.Printf("Servidor em http://localhost%s", addr)

	if err := http.ListenAndServe(addr, handler.Routes()); err != nil {
		log.Fatal(err)
	}

}
