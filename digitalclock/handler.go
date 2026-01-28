package main

import (
	"image/png"
	"net/http"
)

func clockHandler(w http.ResponseWriter, r *http.Request) {
	params, err := parseRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if params.dynamicNow {
		w.Header().Set("Cache-Control", "no-store")
	}

	img := render(params)

	w.Header().Set("Content-Type", "image/png")
	if err := png.Encode(w, img); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}
