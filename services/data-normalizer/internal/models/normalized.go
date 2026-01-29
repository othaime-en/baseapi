package models

import "time"

type NormalizedData struct {
	Source    string                 `json:"source"`
	DataType  string                 `json:"dataType"`
	Timestamp time.Time              `json:"timestamp"`
	Value     interface{}            `json:"value"`
	Metadata  map[string]interface{} `json:"metadata"`
}

type FitnessData struct {
	Steps         int     `json:"steps"`
	Distance      float64 `json:"distance"`
	Calories      int     `json:"calories"`
	ActiveMinutes int     `json:"activeMinutes"`
}
