package main

import (
	"net/http"
	"fmt"
)

type WebServer bool

func (m WebServer) ServeHTTP(w http.ResponseWriter,r *http.Request){
	// fmt.Fprintln(w, "Hii it's a web server")
	// // fmt.Printf("Request is :%+v",r) //printf will print the output in cmd only
	// fmt.Fprintf(w,"Request is :%+v",r) //Fprintf is formatprinting and it'll print in response
	fmt.Fprintf(w,`
	<html>
		<head>Hi</head>
		<body>
			<h1>Kalim from Echo Tutorial...!!!</h1>
		</body>
	</html>`)
}

func main(){
	var k WebServer
	http.ListenAndServe("localhost:8000",k)
}