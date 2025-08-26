package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type Movie struct{
	ID string `json:"id"`
	Isbn string `json:"isbn"`
	Title string `json:"title"`
	Director *Director `json:"director"`
} // Struct

type Director struct{
	Firstname string `json:"firstname"`
	Lastname string `json:"lastname"`
} //Struct

var movies []Movie // Slice

func main(){
	r := mux.NewRouter()

	movies = append(movies, Movie{ID: "1",Isbn: "123",Title: "Dheena",Director: &Director{Firstname: "Kalim",Lastname: "Basha"}})
	movies = append(movies, Movie{ID: "2",Isbn: "234",Title: "GBU",Director: &Director{Firstname: "Adhik",Lastname: "Ravi"}})
	movies = append(movies, Movie{ID: "3",Isbn: "345",Title: "Mankatha",Director: &Director{Firstname: "Venkat",Lastname: "Prabhu"}})


	r.HandleFunc("/movies",getMovies).Methods("GET")
	r.HandleFunc("movies/{id}",getMovie).Methods("GET")
	r.HandleFunc("/movies",createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}",updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}",deleteMovie).Methods("DELETE")

	fmt.Println("Server is starting...")
	log.Fatal(http.ListenAndServe(":8000",r))
}


func getMovies(w http.ResponseWriter,r *http.Request){

}