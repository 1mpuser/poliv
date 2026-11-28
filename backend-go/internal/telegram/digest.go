package telegram

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"poliv/internal/schema"
)

var moscow = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err)
	}
	return loc
}()

func deliveryDay(now time.Time) string {
	local := now.In(moscow)
	if local.Hour() < 12 {
		return ""
	}
	return local.Format(time.DateOnly)
}

func digest(plants []schema.PlantSummary, includeFeeding bool) string {
	var due, upcoming, feeding []string
	for _, plant := range plants {
		name := strings.Join(strings.Fields(plant.Plant.Name), " ")
		switch plant.Water.Status {
		case "late":
			reason := "пора проверить грунт"
			if days := plant.Water.DueInDays; days < 0 {
				reason = fmt.Sprintf("срок прошёл %d дн. назад", -days)
			}
			due = append(due, name+" — "+reason)
		case "soon":
			upcoming = append(upcoming, fmt.Sprintf("%s — проверка через %d дн.", name, plant.Water.DueInDays))
		}
		if includeFeeding && plant.Feed.PausedUntil == nil {
			feeding = appendFeeding(feeding, name, "подкормить", plant.Feed.Status, plant.Feed.DaysSince)
			feeding = appendFeeding(feeding, name, "подкормить по листу", plant.Foliar.Status, plant.Foliar.DaysSince)
		}
	}
	var sections []string
	for _, section := range []struct {
		title string
		lines []string
	}{{"🔴 Проверьте грунт и полейте, если он сухой", due}, {"🟡 Скоро проверить грунт", upcoming}, {"🌿 Подкормка", feeding}} {
		if len(section.lines) > 0 {
			sections = append(sections, section.title+"\n"+strings.Join(section.lines, "\n"))
		}
	}
	if len(sections) == 0 {
		return "🪴 Поливалка\nСегодня срочных и ближайших напоминаний нет."
	}
	message := "🪴 Поливалка\n\n" + strings.Join(sections, "\n\n")
	// Запас до ограничения Telegram в 4096 символов, включая символы вне BMP.
	if runes := []rune(message); len(runes) > 1900 {
		return string(runes[:1900]) + "…\nПолный список — на портале."
	}
	return message
}

func appendFeeding(lines []string, name, action, status string, days *int) []string {
	if status == "off" || status == "" {
		return lines
	}
	if status == "late" {
		detail := "записей о подкормке нет"
		if days != nil {
			detail = fmt.Sprintf("последняя подкормка %d дн. назад", *days)
		}
		return append(lines, fmt.Sprintf("%s — пора %s (%s)", name, action, detail))
	}
	if days != nil && *days >= 7 {
		return append(lines, fmt.Sprintf("%s — %s по графику, с прошлой подкормки %d дн.", name, action, *days))
	}
	return lines
}
