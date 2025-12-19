package db

import (
	"encoding/json"
	"go-todo-list/config"
	"go-todo-list/model"

	"github.com/rs/zerolog/log"

	"os"
	"sync"
)

var (
	Tasks = make(map[int]model.Task)
	Mu    sync.RWMutex
)

func LoadTasks() {
	fileData, err := os.ReadFile(config.AppConfig.FileName)
	if err != nil {
		log.Warn().Msg("task file not found, starting empty")
		return
	}

	if err := json.Unmarshal(fileData, &Tasks); err != nil {
		log.Error().Msgf("failed to unmarshal tasks file: %v", err)
	}

	log.Info().Msgf("loaded %d tasks", len(Tasks))
}

func SaveTasks() error {
	Mu.RLock()
	defer Mu.RUnlock()

	log.Debug().Msg("saving tasks to file")

	fileData, err := json.MarshalIndent(Tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(config.AppConfig.FileName, fileData, 0644)
}

func InitDb() {
	fileName := config.AppConfig.FileName

	// Check if file exists
	info, err := os.Stat(fileName)
	if err == nil {
		// File exists — but check if empty
		if info.Size() > 0 {
			return
		}
	} else if !os.IsNotExist(err) {
		log.Fatal().Msgf("failed to check if file exists: %v", err)
	}

	// Create or overwrite empty file
	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal().Msgf("failed to create file: %v", err)
	}
	defer file.Close()

	// Initialize as empty MAP, not array
	if _, err := file.WriteString("{}"); err != nil {
		log.Fatal().Msgf("failed to write to file: %v", err)
	}
}
