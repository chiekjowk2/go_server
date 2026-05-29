package handlers

import(
	"github.com/gin-gonic/gin"
	"net/http"
	"my-api/models"
	"strconv"
)


var users = []models.User{
	{ID: 1, Name: "Alice", Email: "alice@example.com", IsActive: true},
	{ID: 2, Name: "Bob", Email: "bob@example.com", IsActive: true},
}

func GetUsers(c *gin.Context) {
	c.JSON(http.StatusOK, users)
}

func GetUserByID(c *gin.Context){
	StrId := c.Param("id")
	id, err := strconv.Atoi(StrId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	for _, user :=range users {
		if user.ID == id{
			c.JSON(http.StatusOK, user)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func CreateUser(c *gin.Context){
	newUser := models.User{}

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newUser.ID = len(users) + 1
	newUser.IsActive = true
	users = append(users, newUser)
	c.JSON(http.StatusCreated, newUser)
}