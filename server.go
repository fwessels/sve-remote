package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

func splitBody(body string) (string, string) {
	splitter := false
	init, asm := strings.Builder{}, strings.Builder{}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "___") || strings.HasPrefix(line, "***") {
			splitter = true
		} else if line == "" {
			continue
		} else if !splitter {
			init.WriteString(line + "\n")
		} else {
			asm.WriteString(line + "\n")
		}
	}
	return init.String(), asm.String()
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		// read the body
		body, err := ioutil.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Can't read body", http.StatusBadRequest)
			return
		}

		init, asm := splitBody(string(body))
		z, p := parseInput(init)
		response := exec(asm, z, p)

		// Send a simple response
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, response)
	} else {
		// Handle non-POST requests
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintln(w, "Method not allowed")
	}
}

func server() {
	http.HandleFunc("/uitvoer", handler)

	fmt.Println("Starting server on port 80...")
	if err := http.ListenAndServe(":80", nil); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}

