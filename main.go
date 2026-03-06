package main

import (
	"3-validation-api/Configs"
	"3-validation-api/Internal"
	"fmt"
	"net/http"
)

func main() {
	conf := Configs.GetConfig()
	verifyHandler := Internal.VerifyStruct{
		Conf: conf,
	}
	handler := http.NewServeMux()
	handler.HandleFunc("POST /send", verifyHandler.Send)
	handler.HandleFunc("GET /verify/{hash}", verifyHandler.Verify)

	server := http.Server{
		Addr:    ":8080",
		Handler: handler,
	}
	server.ListenAndServe()

	fmt.Println(conf)
}
