package handlers

import "net/http"

func RootHandler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintf(w, "Hello Root Route") // The same
	w.Write([]byte("Hello Root Route"))
}
