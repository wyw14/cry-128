package api

import "net/http"

func Accepted(w http.ResponseWriter) { w.WriteHeader(http.StatusAccepted) }

func Failure(w http.ResponseWriter, err error) { http.Error(w, err.Error(), http.StatusConflict) }
