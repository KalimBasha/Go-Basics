package middleware

import "github.com/gin-gonic/gin"


//Two ways in writing a request middleware one by directly writing a function another by returning that function

func Authenticate(c *gin.Context){
	if !(c.Request.Header.Get("Token")=="Auth"){  // c.Request is responsible for request middleware
		c.AbortWithStatusJSON(500,gin.H{
			"message":"Token not present",
		})
		return  // to stop the function
	}
	c.Next()  //if it is there, pass to next pipeline in my code logic
}

// // another way
// func Authenticate() gin.HandlerFunc{
// 	// write custom logic to be executed here before the middleware gets executed
// 	return func (c *gin.Context){
// 		if !(c.Request.Header.Get("Token")=="Auth"){
// 			c.AbortWithStatusJSON(500,gin.H{
// 				"message":"Token not present",
// 			})
// 			return  // to stop the function
// 		}
// 		c.Next()
// 	}
// }


// Let's create a response middleware
func AddHeader(c *gin.Context){
	c.Writer.Header().Set("key","value")  // c.Writer is responsible for the response after executing this program it'll add key & value to the header part
	c.Writer.Header().Set("user","kalim")
	c.Next()
}