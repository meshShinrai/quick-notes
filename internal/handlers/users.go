package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/meshShinrai/quick-notes/internal/models"
)

type UserHandler struct{
	db *sql.DB
}

func NewUserHandler(db *sql.DB) *UserHandler{
	return &UserHandler{db:db}
}

func (h *UserHandler) CreateUser(c *gin.Context){
	var input struct{
		Name string `json:"name" binding:"required,min=1, max=100"`	
		Email string `json:"email" binding:"required,min=1, max=100"`	
	}

	if err := c.BindJSON(&input); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	result, err := h.db.Exec(`INSERT INTO Users (content) VALUES?`, input.Name, input.Email)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to created user"})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{
		"id": id,
		"user": input.Name,
		"email": input.Email,
	})

}

func (h *UserHandler) UpdateUser(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error":"Invalid Id"})
		return
	}

	var input struct{
			Name string `json:"name" binding:"required,min=1, max=100"`	
			Email string `json:"email" binding:"required,min=1, max=100"`
	}

	if err := c.BindJSON(&input); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	result, err := h.db.Exec(`UPDATE users SET content = ? WHERE ID = ?`, input, id)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error" : "database error"})
		return
	}

	rowsAffected, _:= result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error":"Failed to Update"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"error":"User Updated"})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	const query = `SELECT id, name, email, created_at, updated_at FROM users ORDER BY created_at DESC` 
	rows, err := h.db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next(){
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt); err != nil{
			c.JSON(http.StatusInternalServerError, gin.H{"error": "data parsing error"})
			return
		}
		users = append(users, user)
	}

	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	const query = `SELECT id, name, email, created_at, updated_at WHERE id = ? LIMIT 1`
	row := h.db.QueryRow(query, id)
	var user models.User
	if err := row.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt); err!=nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid User Id"})
		return
	}

	result, error := h.db.Exec("DELETE id, name, email, crated_at, updated_at WHERE id = ? ", id)
	if error != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "Database error"})
		return
	}

	rowsAffected,_ := result.RowsAffected()
	if rowsAffected == 0{
		c.JSON(http.StatusBadRequest, gin.H{"error": "User Does Not Exist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message":"User deleted"})
}
