package telegram

import (
	"strings"
	"testing"
	"time"

	"poliv/internal/schema"
)

func TestDigestUsesPortalStatuses(t *testing.T) {
	week, overdue := 7, -2
	lastWatered := "2026-11-23T11:15:00+03:00"
	lastFed := "2026-11-21T10:00:00+03:00"
	now, _ := time.Parse(time.DateOnly, "2026-11-28")
	paused := "2026-12-01"
	plants := []schema.PlantSummary{
		{Plant: schema.PlantOut{PlantFields: schema.PlantFields{Name: "Лайм"}}, Water: schema.WaterSummary{Status: "late", DueInDays: -3, LastAt: &lastWatered}},
		{Plant: schema.PlantOut{ID: 2, PlantFields: schema.PlantFields{Name: "Лимон"}}, Water: schema.WaterSummary{Status: "soon", DueInDays: 1}, Feed: schema.FeedSummary{Enabled: true, Status: "late", DueInDays: &overdue, DaysSince: &week, LastAt: &lastFed}},
		{Plant: schema.PlantOut{PlantFields: schema.PlantFields{Name: "Папоротник"}}, Feed: schema.FeedSummary{Enabled: true, Status: "late", DaysSince: &week, PausedUntil: &paused}},
	}
	sent := map[string]string{}
	message := digest(plants, true, now, sent)
	for _, want := range []string{"Лайм — срок прошёл 3 дн. назад. Последний полив 23.11 в 11:15", "Лимон — пора подкормить (последняя подкормка 7 дн. назад)"} {
		if !strings.Contains(message, want) {
			t.Errorf("missing %q in %q", want, message)
		}
	}
	if strings.Contains(message, "Папоротник") || strings.Contains(message, "проверка через") || strings.Contains(digest(plants, false, time.Now(), nil), "подкорм") {
		t.Fatal("unexpected yellow or feeding reminder")
	}
	if next := digest(plants[1:], true, now.AddDate(0, 0, 1), sent); next != "" {
		t.Fatalf("repeated feeding alert: %q", next)
	}
	plants[1].Feed.DaysSince = &overdue
	if early := digest(plants[1:], true, now, map[string]string{}); early != "" {
		t.Fatalf("feeding alert before seven days: %q", early)
	}

}

func TestDeliveryDayUsesMoscowNoon(t *testing.T) {
	for _, tc := range []struct{ at, want string }{
		{"2026-11-28T08:59:59Z", ""},
		{"2026-11-28T09:00:00Z", "2026-11-28"},
		{"2026-11-28T20:59:59Z", "2026-11-28"},
		{"2026-11-28T21:00:00Z", ""},
	} {
		at, err := time.Parse(time.RFC3339, tc.at)
		if err != nil {
			t.Fatal(err)
		}
		if got := deliveryDay(at); got != tc.want {
			t.Errorf("deliveryDay(%s) = %q, want %q", tc.at, got, tc.want)
		}
	}
}

func TestDigestIsSilentWithoutUrgentPlants(t *testing.T) {
	plants := []schema.PlantSummary{
		{Water: schema.WaterSummary{Status: "soon", DueInDays: 1}},
		{Water: schema.WaterSummary{Status: "ok", DueInDays: 3}},
	}
	if got := digest(plants, false, time.Now(), nil); got != "" {
		t.Fatalf("digest = %q, want silence", got)
	}
}
