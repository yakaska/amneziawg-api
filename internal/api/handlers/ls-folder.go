package handlers

import (
	"amneziawg-api/internal/ssh"
	"fmt"
	"io"
	"net/http"
)

func LsFolder() func(writer http.ResponseWriter, request *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		reader, _ := ssh.ConnectSsh()

		responseBytes, err := io.ReadAll(reader)
		if err != nil {
			fmt.Println(err)
		}

		w.Write(responseBytes)
	}
}
