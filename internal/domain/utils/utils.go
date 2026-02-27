package utils

import "simpleParser/internal/domain/models"

func StatusToString(status models.ParsingStatus) string {
	switch status {
	case models.StatusRunning:
		return "Running"
	case models.StatusFinished:
		return "Finished"
	case models.StatusNone:
		fallthrough
	default:
		return "None"
	}
}

func StatusFromString(status string) models.ParsingStatus {
	switch status {
	case "Running":
		return models.StatusRunning
	case "Finished":
		return models.StatusFinished
	case "None":
		fallthrough
	default:
		return models.StatusNone
	}
}
