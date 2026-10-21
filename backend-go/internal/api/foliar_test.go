package api

import (
	"fmt"
	"testing"
	"time"
)

// TestFoliarSeparateFromRoot — листовая подкормка не сбрасывает корневую и не двигает очередь
// удобрений; у неё своя сводка foliar с интервалом растения foliar_interval_days.
func TestFoliarSeparateFromRoot(t *testing.T) {
	requireDB(t)
	admin := adminToken(t)
	_, tok := makeUser(t, admin, "foliarsplit@example.com", "user-pass-1")
	pid := createPlantFor(t, tok, "Фикус")

	var ferts []map[string]any
	getJSON(t, "/api/fertilizers", tok, &ferts)
	fid0 := int(ferts[0]["id"].(float64))
	fid1 := int(ferts[1]["id"].(float64))

	rootAt := time.Now().In(zoneLoc).AddDate(0, 0, -5).Format(time.RFC3339)
	resp := req(t, "POST", "/api/feedings", map[string]any{"plant_id": pid, "fertilizer_type_id": fid0, "method": "root", "fed_at": rootAt}, tok)
	if resp.StatusCode != 201 {
		t.Fatalf("root feeding -> %d", resp.StatusCode)
	}
	resp.Body.Close()
	// листовая сегодня тем же удобрением, что «по очереди» следующее — второе
	var foliarLog map[string]any
	resp = req(t, "POST", "/api/feedings", map[string]any{"plant_id": pid, "fertilizer_type_id": fid1, "method": "foliar"}, tok)
	if resp.StatusCode != 201 {
		t.Fatalf("foliar feeding -> %d", resp.StatusCode)
	}
	decode(t, resp, &foliarLog)
	foliarID := int(foliarLog["id"].(float64))

	var sum map[string]any
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	feed := sum["feed"].(map[string]any)
	if feed["days_since"] != float64(5) {
		t.Fatalf("root days_since %v — листовая сбросила корневую", feed["days_since"])
	}
	next := feed["next"].(map[string]any)
	if int(next["id"].(float64)) != fid1 {
		t.Fatalf("next %v — листовая сдвинула очередь", next)
	}
	foliar := sum["foliar"].(map[string]any)
	if foliar["days_since"] != float64(0) || foliar["status"] != "off" || foliar["due_in_days"] != nil {
		t.Fatalf("foliar без интервала %v", foliar)
	}

	// свой интервал листовой — появляется срок
	var plant map[string]any
	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"foliar_interval_days": 14}, tok)
	if resp.StatusCode != 200 {
		t.Fatalf("patch interval -> %d", resp.StatusCode)
	}
	decode(t, resp, &plant)
	if plant["foliar_interval_days"] != float64(14) {
		t.Fatalf("foliar_interval_days %v", plant["foliar_interval_days"])
	}
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	foliar = sum["foliar"].(map[string]any)
	if foliar["interval_days"] != float64(14) || foliar["due_in_days"] != float64(14) || foliar["status"] != "ok" {
		t.Fatalf("foliar с интервалом %v", foliar)
	}

	// листовая -> корневая: запись снова считается корневой
	resp = req(t, "PATCH", fmt.Sprintf("/api/feedings/%d", foliarID), map[string]any{"method": "root"}, tok)
	if resp.StatusCode != 200 {
		t.Fatalf("patch method -> %d", resp.StatusCode)
	}
	resp.Body.Close()
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	if d := sum["feed"].(map[string]any)["days_since"]; d != float64(0) {
		t.Fatalf("root days_since после смены способа %v", d)
	}
	if d := sum["foliar"].(map[string]any)["days_since"]; d != nil {
		t.Fatalf("foliar days_since после смены способа %v", d)
	}

	// явный null — не отслеживать; 0 — ошибка
	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"foliar_interval_days": nil}, tok)
	decode(t, resp, &plant)
	if plant["foliar_interval_days"] != nil {
		t.Fatalf("null не сбросил интервал: %v", plant["foliar_interval_days"])
	}
	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"foliar_interval_days": 0}, tok)
	resp.Body.Close()
	if resp.StatusCode != 422 {
		t.Fatalf("interval 0 -> %d, ждём 422", resp.StatusCode)
	}

	// чужое растение — 404
	_, other := makeUser(t, admin, "foliarother@example.com", "user-pass-1")
	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"foliar_interval_days": 7}, other)
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("чужое растение -> %d", resp.StatusCode)
	}
}

// TestFeedingPause — пауза подкормок у растения: срок корневой и листовой сдвигается на конец паузы,
// «пора» не показывается; null снимает паузу; плохая дата — 422; чужое растение — 404.
func TestFeedingPause(t *testing.T) {
	requireDB(t)
	admin := adminToken(t)
	_, tok := makeUser(t, admin, "feedpause@example.com", "user-pass-1")
	pid := createPlantFor(t, tok, "Лайм")

	// ни разу не подкармливали — корневая «пора» сегодня; листовая раз в 12 — тоже
	resp := req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"foliar_interval_days": 12}, tok)
	resp.Body.Close()
	var sum map[string]any
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	if s := sum["feed"].(map[string]any)["status"]; s != "late" {
		t.Fatalf("до паузы feed %v", s)
	}

	until := time.Now().In(zoneLoc).AddDate(0, 0, 14).Format("2006-01-02")
	var plant map[string]any
	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"feeding_paused_until": until}, tok)
	if resp.StatusCode != 200 {
		t.Fatalf("pause -> %d", resp.StatusCode)
	}
	decode(t, resp, &plant)
	if plant["feeding_paused_until"] != until {
		t.Fatalf("feeding_paused_until %v", plant["feeding_paused_until"])
	}
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	feed := sum["feed"].(map[string]any)
	if feed["status"] != "ok" || feed["due_date"] != until || feed["due_in_days"] != float64(14) || feed["paused_until"] != until {
		t.Fatalf("feed на паузе %v", feed)
	}
	foliar := sum["foliar"].(map[string]any)
	if foliar["status"] != "ok" || foliar["due_date"] != until {
		t.Fatalf("foliar на паузе %v", foliar)
	}

	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"feeding_paused_until": nil}, tok)
	resp.Body.Close()
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	feed = sum["feed"].(map[string]any)
	if feed["status"] != "late" || feed["paused_until"] != nil {
		t.Fatalf("после снятия паузы %v", feed)
	}

	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"feeding_paused_until": "через две недели"}, tok)
	resp.Body.Close()
	if resp.StatusCode != 422 {
		t.Fatalf("плохая дата -> %d", resp.StatusCode)
	}
	_, other := makeUser(t, admin, "feedpause2@example.com", "user-pass-1")
	resp = req(t, "PATCH", fmt.Sprintf("/api/plants/%d", pid), map[string]any{"feeding_paused_until": until}, other)
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("чужое растение -> %d", resp.StatusCode)
	}
}

// TestFoliarRotation — листовая предлагает следующее удобрение по кругу своими записями.
func TestFoliarRotation(t *testing.T) {
	requireDB(t)
	admin := adminToken(t)
	_, tok := makeUser(t, admin, "foliarrot@example.com", "user-pass-1")
	pid := createPlantFor(t, tok, "Лайм")
	var ferts []map[string]any
	getJSON(t, "/api/fertilizers", tok, &ferts)
	if len(ferts) < 2 {
		t.Skip("нужно два удобрения")
	}
	fid0 := int(ferts[0]["id"].(float64))
	fid1 := int(ferts[1]["id"].(float64))
	for _, id := range []int{fid0, fid1} {
		resp := req(t, "PATCH", fmt.Sprintf("/api/fertilizers/%d", id), map[string]any{"foliar_dose_ml_per_l": 1.5}, tok)
		resp.Body.Close()
	}
	// корневая первым удобрением не трогает листовую очередь
	resp := req(t, "POST", "/api/feedings", map[string]any{"plant_id": pid, "fertilizer_type_id": fid0, "method": "root"}, tok)
	resp.Body.Close()
	var sum map[string]any
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	if n := sum["foliar"].(map[string]any)["next"].(map[string]any); int(n["id"].(float64)) != fid0 {
		t.Fatalf("foliar next до листовых %v", n)
	}
	resp = req(t, "POST", "/api/feedings", map[string]any{"plant_id": pid, "fertilizer_type_id": fid0, "method": "foliar"}, tok)
	resp.Body.Close()
	getJSON(t, fmt.Sprintf("/api/plants/%d/summary", pid), tok, &sum)
	if n := sum["foliar"].(map[string]any)["next"].(map[string]any); int(n["id"].(float64)) != fid1 {
		t.Fatalf("foliar next после листовой %v", n)
	}
}
