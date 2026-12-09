package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	db()
	defer pool.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var name string
		var age int

		err := pool.QueryRow(r.Context(), "SELECT name, age FROM users WHERE id = $1", 42).Scan(&name, &age)
		if err != nil {
			http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Name: %s, Age: %d", name, age)
		fmt.Println("Finished handling Request")
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
