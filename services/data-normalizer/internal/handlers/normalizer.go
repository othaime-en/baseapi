package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/othaime-en/data-normalizer/internal/models"
)

func NormalizeFitnessData(c *gin.Context) {
	var rawData map[string]interface{}
	if err := c.ShouldBindJSON(&rawData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Normalize based on source
	source := rawData["source"].(string)
	normalized := models.NormalizedData{
		Source:    source,
		DataType:  "fitness.steps",
		Timestamp: time.Now(),
		Metadata:  make(map[string]interface{}),
	}

	// Source-specific normalization
	switch source {
	case "fitbit":
		normalized.Value = rawData["activities"].([]interface{})[0].(map[string]interface{})["steps"]
	case "strava":
		normalized.Value = rawData["stats"].(map[string]interface{})["all_run_totals"]
	default:
		normalized.Value = rawData["steps"]
	}

	c.JSON(http.StatusOK, normalized)
}

func NormalizeMusicData(c *gin.Context) {
	// Similar implementation for music data
	c.JSON(http.StatusOK, gin.H{"message": "Music normalization"})
}

func NormalizeCalendarData(c *gin.Context) {
	// Similar implementation for calendar data
	c.JSON(http.StatusOK, gin.H{"message": "Calendar normalization"})
}
