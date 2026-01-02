package main

import (
	"log"
	"io"
	"os"
	"github.com/gin-gonic/gin"
	"net/http"
	"encoding/json"
	"strconv"
)

type CombatEvent struct {
	Timestamp string `json:"timestamp"`
	PlayerName string `json:"player_name"`
	SkillId int `json:"skill_id"`
	SkillName string `json:"skill_name"`
	Damage int `json:"damage"`
	IsCritical bool `json:"is_critical"`
}

var combatEvents []CombatEvent

func main() {
	file, err := os.Open("logs.json")
	if err != nil{
		log.Fatalf("Error: Counld not find logs.json: %v", err)
	}

	defer file.Close()

	b, err := io.ReadAll(file)
	if err != nil{
		log.Fatalf("Could not read data: %v", err)
	}

	err = json.Unmarshal(b, &combatEvents)
	if err != nil{
		log.Fatalf("Error JSON structure mismatch: %v", err)
	}

	router := gin.Default()

	router.GET("/events", getCombatEvents)
	router.GET("/high-damage", getHighDamage)

	router.Run("localhost:8080")
} 

func getCombatEvents(c *gin.Context){
	c.JSON(http.StatusOK, combatEvents)
}

func getHighDamage(c *gin.Context){
    minDmg := c.Query("threshold")
    minVal, err := strconv.Atoi(minDmg)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid number format"})
        return
    }

		highDmg := []CombatEvent{}
    for _, b := range combatEvents {
        if b.Damage >= minVal {
           highDmg = append(highDmg, b)
				 }
    }
    c.IndentedJSON(http.StatusOK, highDmg)
} 








