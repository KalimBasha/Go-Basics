package routes

import (
	"crud/controllers"

	"github.com/gin-gonic/gin"
)

func TodoGroup(r *gin.Engine){
	user := r.Group("/todos")
	{
		//routes
		user.POST("",controllers.TodoCreate)
		user.GET("",controllers.GetTodos)
		user.GET("/:id",controllers.GetTodo)
		user.PATCH("/:id",controllers.TodoUpdate)
		user.DELETE("/:id",controllers.TodoDelete)
	}
}