package main

import (
	"fmt"
	"net/http"
	"strings"
)

func main() {
	// Serve static files from the "static" directory
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve static pages. Paths have no trailing slash, so "" is the home page.
	pages := map[string]string{
		"":                           "./index.html",
		"/uses":                      "./uses.html",
		"/projects/insightface-api":  "./insightface-api.html",
		"/projects/keeptune":         "./keeptune.html",
		"/projects/keeptune/privacy": "./keeptune-privacy.html",
	}

	// Crawlers look for these files at the root.
	for _, file := range []string{"robots.txt", "sitemap.xml", "llms.txt"} {
		http.HandleFunc("/"+file, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, file)
		})
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if file, ok := pages[strings.TrimSuffix(r.URL.Path, "/")]; ok {
			http.ServeFile(w, r, file)
			return
		}
		http.NotFound(w, r)
	})

	fmt.Println("Server starting on port 8090...")
	if err := http.ListenAndServe(":8090", nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
