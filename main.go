package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func main(){
	http.HandleFunc("/", func(w http.ResponseWriter,r *http.Request){
		http.ServeFile(w,r,"index.html")
	})
    http.HandleFunc("/process-data", dataHandler)

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func dataHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		http.Error(w, "no", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil{
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	user := r.FormValue("username")
	idString := r.FormValue("id")

	realID, err := strconv.Atoi(idString)
    if err != nil {
        fmt.Println("Error converting ID to number:", err)
        http.Error(w, "ID must be a number", http.StatusBadRequest)
        return
    }

	fmt.Printf("Received: User=%s, id=%d\n", user, realID)

	fmt.Fprintf(w, "Success! ID saved: %d", realID)
}
