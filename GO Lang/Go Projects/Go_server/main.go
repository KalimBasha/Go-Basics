package main

import (
	"fmt"
	"log"
	"net/http"
)


func helloHandler(w http.ResponseWriter,r *http.Request){
if r.URL.Path != "/hello"{
	http.Error(w,"404 page not found from kalim basha's server",http.StatusNotFound)
	return
}
if r.Method != "GET"{
	http.Error(w,"Method not Allowed!!!!!!!!!!!",http.StatusBadRequest)
	return
}
fmt.Fprintf(w,"Hello World")
}

func formHandler(w http.ResponseWriter,r * http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w,"ParseForm error :%v",err)
		return
	}
	name := r.FormValue("name")
	address := r.FormValue("add")
	fmt.Fprintf(w,"Name : %s\n",name)
	fmt.Fprintf(w,"Address : %s\n",address)
}


func main(){
	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/",fileServer)
	http.HandleFunc("/hello",helloHandler)
	http.HandleFunc("/form",formHandler)

	fmt.Println("Starting the server...")
	if err := http.ListenAndServe(":8000",nil); err != nil {
		log.Fatal(err)
	}
}