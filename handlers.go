package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GET ALL USERS
func GetUsers(c *gin.Context) {
	c.JSON(http.StatusOK, users)
}

// GET USER BY ID
func GetUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for _, user := range users {
		if user.ID == id {
			c.JSON(http.StatusOK, user)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "User not found",
	})
}

// CREATE USER
func CreateUser(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	users = append(users, user)

	c.JSON(http.StatusCreated, user)
}

// UPDATE USER
func UpdateUser(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var updated User

	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	for i, user := range users {
		if user.ID == id {
			users[i] = updated
			users[i].ID = id

			c.JSON(http.StatusOK, users[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "User not found",
	})
}

// DELETE USER
func DeleteUser(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	for i, user := range users {

		if user.ID == id {

			users = append(users[:i], users[i+1:]...)

			c.JSON(http.StatusOK, gin.H{
				"message": "User deleted",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "User not found",
	})
}