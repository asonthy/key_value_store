package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	r := mux.NewRouter()
	r.HandleFunc("/", helloMuxHandler)
	r.HandleFunc("/v1/{key}", keyValuePutHandler).Methods("PUT")
	r.HandleFunc("/v1/{key}", keyValueGetHandler).Methods("GET")

	// r.HandleFunc("/articles/{category}/", ArticlesCategoryHandler)
	// r.HandleFunc("/articles/{category}/{id:[0-9]+}", ArticlesHandler)
	log.Fatal(http.ListenAndServe(":8080", r))
	// Example usage
	kvs.Set("foo", "bar")
	value, err := kvs.Get("foo")
	if err != nil {
		panic(err)
	}
	println("Value for 'foo':", value)

	err = kvs.Delete("foo")
	if err != nil {
		panic(err)
	}

	keys := kvs.Keys()
	println("Keys in store:", len(keys))
}
