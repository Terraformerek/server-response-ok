package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.String("port", ":8080", "адрес для прослушивания, например :8080 или 127.0.0.1:8080")
	flag.Parse()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	fmt.Println("Слушаю", *port)
	log.Fatal(http.ListenAndServe(*port, handler))
}
