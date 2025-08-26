package main

import (
	// "io/ioutil"
	// "io"
	// "log"
	"io"
	"net/http"
	"os"

	// "os"
	"project1/initializers"
	// "project1/logger"

	// "project1/middleware"
	// "time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus" //package for logrus
)

func init(){
	initializers.LoadEnvVariables()
}




// //Basic Crud Api's using Gin

// func main(){
// 	var router = gin.Default()

// 	router.GET("/",func(c *gin.Context){
// 		// c.String(http.StatusOK, "hello world")
// 		c.JSON(http.StatusOK,gin.H{
// 			"message":"successful as of now with loadVariables",
// 		})
// 	})

// 	router.POST("/post",PostMethod)
// 	router.GET("/getData",GetQueryString)
// 	router.GET("/GetUrlData/:name/:age",GetUrlData)  // dynamic url mapping

// 	// router.Run()

// 	// http.ListenAndServe(":3000",router) // as same as router.Run()

// 	server := &http.Server{
// 		Addr: ":9000",
// 		Handler: router,
// 		ReadTimeout: 10 * time.Second,
// 		WriteTimeout: 10 * time.Second,
// 	}  // this is the instance created for the server to add server properties and custom configurations

// 	server.ListenAndServe()
// }

// func PostMethod(c *gin.Context){
// 	value, _ := ioutil.ReadAll(c.Request.Body)
// 	c.JSON(http.StatusOK,gin.H{
// 		"input from user":string(value),
// 	})
// }

// // http :\\localhost:8080/getData ? name=kalim&age=20  :: after ? whatever comes it is query params
// func GetQueryString(c *gin.Context){
// 	name := c.Query("name")
// 	c.JSON(200,gin.H{
// 		"data":"Hi "+name+", Welcomes you to this Gin framework tutorial!!!",
// 		"name":name,
// 	})
// }


// // http :\\localhost:8080/getUrlData/name/age  :: after endpoint & / whatever comes it is url params
// func GetUrlData(c *gin.Context){
// 	name := c.Param("name")
// 	age := c.Param("age")
// 	c.JSON(200,gin.H{
// 		"data":"Hi "+name+", Welcomes you to this Gin framework tutorial!!!",
// 		"age":age,
// 	})
// }








// // Route Grouping
// func main(){
// 	var router = gin.Default()

// 	router.GET("/GetUrlData/:name/:age",GetUrlData)  // dynamic url mapping

// 	auth := gin.BasicAuth(gin.Accounts{
// 		"user"/*username*/:"pass"/*password of user*/,
// 	})  // Basic Authentication mechanism for the admin  adn pass to group

// 	// This route for admin specific
// 	admin := router.Group("/admin",auth)
// 	{
// 		admin.GET("/get",Get)
// 		admin.GET("/getData",GetQueryString)
// 	}

// 	// This route is for client specific
// 	client := router.Group("/client")
// 	{
// 		client.GET("/getData",GetQueryString)
// 		client.POST("/post",PostMethod)
// 	}

// 	// This is known as route grouping means grouping the routes to whom it belongs to

// 	server := &http.Server{
// 		Addr: ":9000",
// 		Handler: router,
// 		ReadTimeout: 10 * time.Second,
// 		WriteTimeout: 10 * time.Second,
// 	}  // this is the instance created for the server to add server properties and custom configurations

// 	server.ListenAndServe()
// }

// func Get(c *gin.Context){
// 	// c.String(http.StatusOK, "hello world")
// 	c.JSON(http.StatusOK,gin.H{
// 		"message":"successful with route grouping...",
// 	})
// }

// func PostMethod(c *gin.Context){
// 	value, _ := ioutil.ReadAll(c.Request.Body)
// 	c.JSON(http.StatusOK,gin.H{
// 		"input from user":string(value),
// 	})
// }

// func GetQueryString(c *gin.Context){
// 	name := c.Query("name")
// 	c.JSON(200,gin.H{
// 		"data":"Hi "+name+", Welcomes you to this Gin framework tutorial!!!",
// 		"name":name,
// 	})
// }

// func GetUrlData(c *gin.Context){
// 	name := c.Param("name")
// 	age := c.Param("age")
// 	c.JSON(200,gin.H{
// 		"data":"Hi "+name+", Welcomes you to this Gin framework tutorial!!!",
// 		"age":age,
// 	})
// }







// MIDDLEWARE 

// func main(){
// 	router := gin.New()   // New also same like Default but it doesn't print the log files in console
// 	// router.Use(middleware.Authenticate) //we're using the middleware here and it will applies to all routes
 
// 	router.GET("/get",middleware.Authenticate,middleware.AddHeader,Get)  // middleware is specific only to this route and here both request and response middlewares we're using
// 	router.GET("/getData",GetQueryString)
// 	router.GET("/GetUrlData/:name/:age",GetUrlData)  // dynamic url mapping

// 	admin := router.Group("/admin",middleware.Authenticate)  //specific to this group route
// 	{
// 		admin.POST("/post",PostMethod)
// 	}

// 	router.Run()
// }

// func Get(c *gin.Context){
// 	// c.String(http.StatusOK, "hello world")
// 	c.JSON(http.StatusOK,gin.H{
// 		"message":"successful with route grouping...",
// 	})
// }

// func PostMethod(c *gin.Context){
// 	value, _ := ioutil.ReadAll(c.Request.Body)
// 	c.JSON(http.StatusOK,gin.H{
// 		"input from user":string(value),
// 	})
// }

// func GetQueryString(c *gin.Context){
// 	name := c.Query("name")
// 	c.JSON(200,gin.H{
// 		"data":"Hi "+name+", Welcomes you to this Gin framework tutorial!!!",
// 		"name":name,
// 	})
// }

// func GetUrlData(c *gin.Context){
// 	name := c.Param("name")
// 	age := c.Param("age")
// 	c.JSON(200,gin.H{
// 		"data":"Hi "+name+", Welcomes you to this Gin framework tutorial!!!",
// 		"age":age,
// 	})
// }







// LOGGING

// func main(){
// 	// default logging in gin
// 	router := gin.Default()

// 	// also we can create New() but it will not print the logging info to console
// 	// router := gin.New()

// 	// To create a separate file to store the logger information.
// 	f, _ := os.Create("logging.log")  // os.Create() is used to create the file with the filename mentioned in parathesis.

// 	// used to change the format of route in the logging info
// 	gin.DebugPrintRouteFunc = func (httpMethod, absolutePath, handlerName string,nuHandlers int)  {
// 		log.Printf("endpoint is %v %v %v %v\n",httpMethod,absolutePath,handlerName,nuHandlers)  // see the console for difference after executing this
// 	}
// 	// before - GET    /get                      --> main.Get (3 handlers)
// 	// after - endpoint is GET /get main.Get 3

// 	gin.DefaultWriter = io.MultiWriter(f) //DefaultWriter contains all the logging and recovery info's of gin and MultiWriter is used to write those datas into the given file and not in the console.
// 	gin.DefaultWriter = io.MultiWriter(f,os.Stdout) // used to print the logger info in file as well as console.

// 	router.Use(gin.LoggerWithFormatter(logger.FormatLogs))
// 	// router.Use(gin.LoggerWithFormatter(logger.LoggerJsonFormats))
// 	router.GET("/get",Get)
// 	router.Run()
// }

// func Get(c *gin.Context){
// 	c.JSON(http.StatusOK,gin.H{
// 		"message" : "This program is for logging in Gin",
// 	})
// }







// LOGRUS logging framework in Gin

func main(){

	logrus.SetReportCaller(true) // this line is used to give the info along with func name and also the line number in the log.
	logrus.SetFormatter(&logrus.TextFormatter{
		DisableTimestamp: true, // it'll not include timestamp in logs
		FullTimestamp: false,
	})
	logrus.SetFormatter(&logrus.JSONFormatter{
		DisableTimestamp: false,
		PrettyPrint: true,
	}) // it will give the log in json format


	// logrus example usage and it provides more log levels
	/* This is as per hierarchy(i.e from high level to low level)
	Trace
	Debug
	Info
	Warn
	Error
	Fatal
	Panic*/

	// f,_ := os.Create("logrus.log")
	// logrus.SetOutput(f)  // to create and store the logrus info in file and this will only print the info in file

	f,_ := os.Create("logrus.log")
	multi := io.MultiWriter(f,os.Stdout) // this line will print both in console as well as in file.
	logrus.SetOutput(multi)

	logrus.SetLevel(logrus.TraceLevel)  //used to set the loglevels
	// logrus.Traceln("Trace")  // it is like printing to see the difference
	// logrus.Debugln("Debug")
	// logrus.Infoln("Info")
	// logrus.Warnln("Warn")
	// logrus.Panicln("Panic")  // when it executes the program will exit as panic level makes it to execute with error and statuscode of 2.
	// logrus.Fatalln("Fatal") // when it executes the program will also exit as fatal level makes it to execute with error and statuscode of 1.
	// atlast see the output in screenshots

	router := gin.New()
	router.GET("/get",Get)
	router.Run()
}

func Get(c *gin.Context){

	logrus.WithField("Info","CreateFile").Info("Info reg-File is Creating")
	logrus.WithField("Debug","CreateFile").Debug("File is creating")

	fi,err := os.Create("a/ withfield.log")
	if err != nil{
		logrus.WithFields(logrus.Fields{
			"method":"CreateFile",
			"error":true,
		}).Error(err.Error())
	}
	logrus.WithField("Debug","EndFileCreation").Debug("File Creation Ended")

	multi := io.MultiWriter(fi,os.Stdout)
	logrus.SetOutput(multi)

	c.JSON(http.StatusOK,gin.H{
		"data" : "This is from LOGRUS logging framework for Gin",
	})
}