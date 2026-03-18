package main

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func main() {
	router := httprouter.New()
	router.GET("/", handleGet)
	router.POST("/", handlePost)

	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	server.ListenAndServe()
}

func handleGet(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	fmt.Fprint(writer, "Hello Get")

}

func handlePost(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	fmt.Fprint(writer, "Hello Post")
}

func handleGetParams(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	text := "Product " + params.ByName("id")
	fmt.Fprint(writer, text)
}
