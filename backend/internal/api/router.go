package api

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/compliance-copilot/backend/internal/db"
	"github.com/compliance-copilot/backend/internal/models"
	"github.com/compliance-copilot/backend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Deps struct {
	Regs   *db.RegulationRepo
	Tasks  *db.TaskRepo
	Ingest *services.IngestService
	Log    *slog.Logger
}

// NewRouter wires all HTTP routes. Handlers stay thin and delegate to repos
// and services — routing concerns (status codes, parsing) stay here.
func NewRouter(d *Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestLogger(d.Log))
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	}))

	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := r.Group("/api/v1")
	{
		api.GET("/stats", statsHandler(d))
		api.GET("/regulations", listRegulations(d))
		api.GET("/regulations/top-risks", topRisks(d))
		api.GET("/regulations/:id", getRegulation(d))
		api.GET("/tasks", listTasks(d))
		api.PATCH("/tasks/:id", updateTaskStatus(d))
		api.POST("/ingest/run", runIngest(d))
		api.GET("/gap-analysis", gapAnalysisHandler(d))
	}
	return r
}

func listRegulations(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
		source := c.Query("source")
		if limit <= 0 || limit > 200 {
			limit = 50
		}
		items, err := d.Regs.List(c.Request.Context(), limit, offset, source)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if items == nil {
			items = []db.ListItem{}
		}
		c.JSON(http.StatusOK, gin.H{"items": items, "limit": limit, "offset": offset})
	}
}

func getRegulation(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		item, err := d.Regs.GetDetail(c.Request.Context(), id)
		if err == db.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, item)
	}
}

func topRisks(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "6"))
		if limit <= 0 || limit > 50 {
			limit = 6
		}
		items, err := d.Regs.TopRisks(c.Request.Context(), limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if items == nil {
			items = []db.ListItem{}
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func listTasks(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		items, err := d.Tasks.List(c.Request.Context(), status)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if items == nil {
			items = []db.TaskListItem{}
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

type updateTaskReq struct {
	Status models.TaskStatus `json:"status" binding:"required"`
}

func updateTaskStatus(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var req updateTaskReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		switch req.Status {
		case models.StatusPending, models.StatusInProgress, models.StatusCompleted:
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "status must be PENDING, IN_PROGRESS or COMPLETED"})
			return
		}
		t, err := d.Tasks.UpdateStatus(c.Request.Context(), id, req.Status)
		if err == db.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, t)
	}
}

func statsHandler(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, err := d.Regs.Stats(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, s)
	}
}

func runIngest(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		if d.Ingest == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ingest service unavailable"})
			return
		}
		res, err := d.Ingest.Run(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "partial": res})
			return
		}
		c.JSON(http.StatusOK, res)
	}
}
