package handlers

import (
	"amneziawg-api/internal/api/utils"
	"amneziawg-api/internal/client"
	"amneziawg-api/internal/storage"
	"errors"
	"log"
	"net/http"
	"strconv"
)

func GetClients(s storage.ClientStorage) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		clients, err := s.GetAll(request.Context())
		if err != nil {
			utils.WriteError(writer, http.StatusInternalServerError, err)
			return
		}
		utils.WriteJSON(writer, http.StatusOK, clients)
	}
}

func GetClient(clientStorage storage.ClientStorage) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		id, err := strconv.Atoi(request.PathValue("id"))
		if err != nil {
			utils.WriteError(writer, http.StatusBadRequest, err)
			return
		}

		cl, err := clientStorage.Get(request.Context(), id)
		if err != nil {
			utils.WriteError(writer, http.StatusNotFound, err)
			return
		}

		err = utils.WriteJSON(writer, http.StatusOK, cl)
		if err != nil {
			log.Println(err)
		}
	}
}

func AddClient(clientStorage storage.ClientStorage) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		cl, err := utils.DecodeJSON[client.Client](request)
		if err != nil {
			utils.WriteError(writer, http.StatusBadRequest, err)
			return
		}

		id, err := clientStorage.Add(request.Context(), &cl)
		if err != nil {
			utils.WriteError(writer, http.StatusInternalServerError, err)
			return
		}

		type addedResponse struct {
			Id int `json:"id"`
		}

		utils.WriteJSON(writer, http.StatusOK, addedResponse{Id: id})
	}
}

func DeleteClient(clientStorage storage.ClientStorage) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, request *http.Request) {
		id, err := strconv.Atoi(request.PathValue("id"))
		if err != nil {
			utils.WriteError(writer, http.StatusBadRequest, err)
			return
		}

		if err := clientStorage.Delete(request.Context(), id); err != nil {
			switch {
			case errors.Is(err, storage.ClientNotFoundError):
				utils.WriteError(writer, http.StatusNotFound, err)
				return
			default:
				utils.WriteError(writer, http.StatusInternalServerError, err)
				return
			}
		}

		writer.WriteHeader(http.StatusNoContent)
	}
}
