package app

import (
	"fmt"
	"net/http"
)

func Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello! you can check metrics: http://localhost:8080/metrics")
	}
}
