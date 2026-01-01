package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"portfolio-api/internal/model"
)

type ProjectHandler struct {
	DB *pgx.Conn
}

func (h *ProjectHandler) GetProjects(c *gin.Context) {
	rows, err := h.DB.Query(
		context.Background(),
		"SELECT id, name, created_at, technical_frameworks, description FROM projects",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var projects []model.Project

	for rows.Next() {
		var p model.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.CreatedAt, &p.TechnicalFrameworks, &p.Description); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		projects = append(projects, p)
	}

	c.JSON(http.StatusOK, projects)
}
