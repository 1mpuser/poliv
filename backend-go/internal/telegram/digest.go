package telegram

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"poliv/internal/schema"
	"poliv/internal/summary"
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

type alertLine struct {
	text       string
	feedingKey string
	reference  string
}

func digest(plants []schema.PlantSummary, includeFeeding bool, now time.Time, alerted map[string]string) string {
	var due, feeding []alertLine
	for _, plant := range plants {
		name := strings.Join(strings.Fields(plant.Plant.Name), " ")
		if runes := []rune(name); len(runes) > 120 {
			name = string(runes[:120]) + "…"
		}
		if plant.Water.Status == "late" {
			reason := "пора проверить грунт"
			if days := plant.Water.DueInDays; days < 0 {
				reason = fmt.Sprintf("срок прошёл %d дн. назад", -days)
			}
			watering := "Полив пока не записан"
			if at := plant.Water.LastAt; at != nil {
				if watered, err := time.Parse(time.RFC3339, *at); err == nil {
					watering = "Последний полив " + watered.In(moscow).Format("02.01 в 15:04")
				}
			}
			due = append(due, alertLine{text: name + " — " + reason + ". " + watering})
		}
		if includeFeeding && plant.Feed.PausedUntil == nil {
			if line, ok := feedingAlert(plant.Plant, name, "root", "подкормить", plant.Feed.Status, plant.Feed.LastAt, plant.Feed.DaysSince, now, alerted); ok {
				feeding = append(feeding, line)
			}
			if line, ok := feedingAlert(plant.Plant, name, "foliar", "подкормить по листу", plant.Foliar.Status, plant.Foliar.LastAt, plant.Foliar.DaysSince, now, alerted); ok {
				feeding = append(feeding, line)
			}
		}
	}
	if len(due) == 0 && len(feeding) == 0 {
		return ""
	}
	var message strings.Builder
	message.WriteString("🪴 Поливалочка")
	const overflow = "\n… Остальные растения — на портале."
	for _, section := range []struct {
		title string
		lines []alertLine
	}{{"🔴 Проверьте грунт и полейте, если он сухой", due}, {"🌿 Пора подкормить", feeding}} {
		if len(section.lines) == 0 {
			continue
		}
		title := "\n\n" + section.title
		for _, line := range section.lines {
			if message.Len()+len(title)+1+len(line.text)+len(overflow) > 4000 {
				message.WriteString(overflow)
				return message.String()
			}
			message.WriteString(title)
			title = ""
			message.WriteByte('\n')
			message.WriteString(line.text)
			if line.feedingKey != "" && alerted != nil {
				alerted[line.feedingKey] = line.reference
			}
		}
	}
	return message.String()
}

func feedingAlert(plant schema.PlantOut, name, method, action, status string, lastAt *string, days *int, now time.Time, alerted map[string]string) (alertLine, bool) {
	if status != "late" {
		return alertLine{}, false
	}
	reference := ""
	detail := "записей о подкормке нет"
	if days != nil && lastAt != nil {
		if *days < 7 {
			return alertLine{}, false
		}
		reference = *lastAt
		detail = fmt.Sprintf("последняя подкормка %d дн. назад", *days)
	} else {
		added, err := time.Parse(time.RFC3339, plant.AddedAt)
		if err != nil || summary.DateDiff(summary.LocalDate(now, moscow), summary.LocalDate(added, moscow)) < 7 {
			return alertLine{}, false
		}
	}
	key := fmt.Sprintf("%d:%s", plant.ID, method)
	if previous, ok := alerted[key]; ok && previous == reference {
		return alertLine{}, false
	}
	return alertLine{text: fmt.Sprintf("%s — пора %s (%s)", name, action, detail), feedingKey: key, reference: reference}, true
}
