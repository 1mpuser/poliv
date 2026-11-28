package telegram

import (
	"strings"
	"testing"
	"time"

	"poliv/internal/schema"
)

func TestDigestUsesPortalStatuses(t *testing.T) {
	week, overdue := 7, -2
	paused := "2026-12-01"
	plants := []schema.PlantSummary{
		{Plant: schema.PlantOut{PlantFields: schema.PlantFields{Name: "Лайм"}}, Water: schema.WaterSummary{Status: "late", DueInDays: -3}},
		{Plant: schema.PlantOut{PlantFields: schema.PlantFields{Name: "Лимон"}}, Water: schema.WaterSummary{Status: "soon", DueInDays: 1}, Feed: schema.FeedSummary{Enabled: true, Status: "late", DueInDays: &overdue, DaysSince: &week}},
		{Plant: schema.PlantOut{PlantFields: schema.PlantFields{Name: "Папоротник"}}, Feed: schema.FeedSummary{Enabled: true, Status: "late", DaysSince: &week, PausedUntil: &paused}},
	}
	message := digest(plants, true)
	for _, want := range []string{"Лайм — срок прошёл 3 дн. назад", "Лимон — пора подкормить (последняя подкормка 7 дн. назад)"} {
		if !strings.Contains(message, want) {
			t.Errorf("missing %q in %q", want, message)
		}
	}
	if strings.Contains(message, "Папоротник") || strings.Contains(message, "проверка через") || strings.Contains(digest(plants, false), "подкорм") {
		t.Fatal("unexpected yellow or feeding reminder")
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
	if got := digest(plants, false); got != "" {
		t.Fatalf("digest = %q, want silence", got)
	}
}
