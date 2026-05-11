package main

import (
	"io"
	"html/template"
	"encoding/json"
	"net/http"
	"log"
	"strings"
	"strconv"
	"fmt"
)

type Artist struct {
	Id int `json:"id"`
	Image string `json:"image"`
	Name string `json:"name"`
	Members []string `json:"members"`
	CreationDate int `json:"creationDate"`
	FirstAlbum string `json:"firstAlbum"`
	Locations string `json:"locations"`
	ConcertDate string `json:"concertDate"`
	Relations string `json:"relations"`
}

type Relation struct {
	Id int `json:"id"`
	DatesLocation map[string][]string `json:"datesLocations"`
}

type Relations struct {
	Index []Relation `json:"index"`
}

type PageData struct {
	Artist Artist
	Relation Relation
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/artist/", artistHandler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	dat := r.URL.Path
	if dat != "/" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data, err := fetchArtists()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func artistHandler(w http.ResponseWriter, r *http.Request) {
	dat := r.URL.Path
	numStr := strings.TrimPrefix(dat, "/artist/")
	n, err := strconv.Atoi(numStr)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data, err := fetchArtists()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	for _, artist := range data {
		if artist.Id == n {
			tmpl, err := template.ParseFiles("templates/artist.html")
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			relation, err := fetchRelation(n)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			pageData := PageData{Artist: artist, Relation: relation}
			tmpl.Execute(w, pageData)
			return
		}
	}

	http.Error(w, "Artist Not Found", http.StatusNotFound)
}

func fetchArtists() ([]Artist, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, err
	}
	
	defer resp.Body.Close()
	byt, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	

	var artists []Artist
	if err := json.Unmarshal(byt, &artists); err != nil {
		return nil, err
	}

	return artists, nil
}

func fetchRelation(id int) (Relation, error) {
	resp, err := http.Get(fmt.Sprintf("https://groupietrackers.herokuapp.com/api/relation/%d", id))
	if err != nil {
		return Relation{}, err
	}

	defer resp.Body.Close()
	byt, err := io.ReadAll(resp.Body)
	if err != nil {
		return Relation{}, err
	}

	var relation Relation
	if err := json.Unmarshal(byt, &relation); err != nil {
		return Relation{}, err
	}

	return relation, nil
}
