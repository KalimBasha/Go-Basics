package controllers

import (
	"crud/initializers"
	"crud/models"

	"github.com/gin-gonic/gin"
)

// POST method
func TodoCreate(c *gin.Context){
	// Get data from request body
	var body struct{
		Content string
		Status bool
	}
	c.Bind(&body)

	//Create a todo
	todo := models.Todo{Content:body.Content,Status:body.Status}
	result := initializers.DB.Create(&todo)

	if result.Error != nil{
		c.Status(400)
		return
	}
	c.JSON(200,gin.H{
		"todo":todo,
	})
}


// GET All method
func GetTodos(c *gin.Context){
	var todos []models.Todo
	initializers.DB.Find(&todos)  // for getting from database

	c.JSON(200,gin.H{
		"All Todos":todos,
	})
}


// GET Specific Method
func GetTodo(c *gin.Context){
	id := c.Param("id")

	var todo models.Todo
	initializers.DB.First(&todo,id)

	c.JSON(200,gin.H{
		"Todo Data":todo,
	})
}


//Update method
func TodoUpdate(c *gin.Context){
	id := c.Param("id")

	// get the data from request body
	var body struct{
		Content string
		Status bool
	}
	c.Bind(&body)

	//getting the todo
	var todo models.Todo
	initializers.DB.First(&todo,id)

	//updating the todo
	initializers.DB.Model(&todo).Updates(models.Todo{
		Content:body.Content,
		Status: body.Status,
	})

	c.JSON(200,gin.H{
		"Message":"Todo Updated Successfully...",
		"todo":todo,
	})
}


//Delete Method
func TodoDelete(c *gin.Context){
	id := c.Param("id")
	initializers.DB.Delete(&models.Todo{},id)

	c.JSON(200,gin.H{
		"Message":"Todo Deleted Successfully!!!",
	})
}