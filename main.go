package main

import (
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)

	port := ":8080"
	log.Printf("服务器启动成功，访问地址: http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
