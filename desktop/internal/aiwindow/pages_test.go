package aiwindow

import (
	"strings"
	"testing"
	"time"

	"github.com/1lck/Lithe-IDEA/desktop/internal/i18n"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

// pageScenario puts the window on one page, tab or dialog over the synthetic data.
type pageScenario struct {
	id    string
	page  Page
	setUp func(m *Model)
	// captured scenarios are the ones the visual capture saves as screenshots.
	captured bool
}

// pageScenarios are every page, tab and dialog of the window: the visual capture saves the
// captured ones, and TestEveryPagePaints paints all of them.
func pageScenarios() []pageScenario {
	return []pageScenario{
		{id: "sessions", page: PageSessions, captured: true, setUp: func(m *Model) { m.toggleFolder(testHome + "/work/atlas") }},
		{id: "sessions-detail", page: PageSessions, captured: true, setUp: func(m *Model) {
			m.toggleFolder(testHome + "/work/atlas")
			m.wait()
			m.toggleDetail(m.sessions.folderSessions(testHome + "/work/atlas")[0])
		}},
		{id: "sessions-agent", page: PageSessions, setUp: func(m *Model) { m.showAgent(alphaKey) }},
		{id: "library-instructions", page: PageLibrary, captured: true},
		{id: "library-instructions-new-set", page: PageLibrary, setUp: func(m *Model) { m.newSet() }},
		{id: "library-confirm", page: PageLibrary, setUp: func(m *Model) {
			m.ask("Replace the file?", "It has lines Lithe did not write.", "Replace", func() {})
		}},
		{id: "library-servers", page: PageLibrary, captured: true, setUp: func(m *Model) { m.showLibraryTab(libraryServers) }},
		{id: "library-server-dialog", page: PageLibrary, captured: true, setUp: func(m *Model) {
			m.showLibraryTab(libraryServers)
			m.openServer("docs-search")
		}},
		{id: "library-server-new", page: PageLibrary, setUp: func(m *Model) {
			m.showLibraryTab(libraryServers)
			m.openServer("")
		}},
		{id: "library-skills", page: PageLibrary, captured: true, setUp: func(m *Model) { m.showLibraryTab(librarySkills) }},
		{id: "library-hooks", page: PageLibrary, captured: true, setUp: func(m *Model) { m.showLibraryTab(libraryHooks) }},
		{id: "library-hook-dialog", page: PageLibrary, setUp: func(m *Model) {
			m.showLibraryTab(libraryHooks)
			m.openHook("hook-1")
		}},
		{id: "library-hook-new", page: PageLibrary, setUp: func(m *Model) {
			m.showLibraryTab(libraryHooks)
			m.openHook("")
		}},
		{id: "usage-overview", page: PageUsage, captured: true},
		{id: "usage-today", page: PageUsage, captured: true, setUp: func(m *Model) { m.setPeriod(periodToday) }},
		{id: "usage-24h", page: PageUsage, captured: true, setUp: func(m *Model) {
			m.opts.Now = func() time.Time { return testNow.Add(19*time.Hour + 30*time.Minute) }
			m.setPeriod(period24h)
		}},
		{id: "usage-requests", page: PageUsage, captured: true, setUp: func(m *Model) { m.showUsageTab(usageRequests) }},
		{id: "usage-requests-failed", page: PageUsage, setUp: func(m *Model) {
			m.showUsageTab(usageRequests)
			m.wait()
			m.showRequests(true, nil)
		}},
		{id: "usage-request-detail", page: PageUsage, captured: true, setUp: func(m *Model) {
			m.showUsageTab(usageRequests)
			m.wait()
			picked := m.usage.requests.list.Calls[0]
			m.usage.requests.detail = &picked
		}},
		{id: "usage-sessions", page: PageUsage, captured: true, setUp: func(m *Model) { m.showUsageTab(usageSessions) }},
	}
}

// openScenario builds the production window for one scenario in a language and appearance and
// starts its model; the caller opens a driver over its config and settles the scenario.
func openScenario(t *testing.T, language i18n.Language, dark bool, page Page) (*window, *hostLog) {
	t.Helper()
	log := &hostLog{}
	opts := testOptions(newFakeSource(), log)
	opts.Language = func() i18n.Language { return language }
	opts.Dark = func() bool { return dark }
	w := &window{ctrl: NewController(opts)}
	w.model = newModel(opts, page, func() { w.inv.Invalidate() })
	t.Cleanup(func() {
		w.model.close()
		w.model.running.Wait()
	})
	return w, log
}

// Every page, tab and dialog paints in both appearances. Run with -tags dev (scripts/desktop/check.sh
// does), Viva's attribute checks stop the paint at an attribute an element does not support, which
// is a panic in a development build of the app.
func TestEveryPagePaints(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scenario := range pageScenarios() {
			name := scenario.id + "-light"
			if dark {
				name = scenario.id + "-dark"
			}
			t.Run(name, func(t *testing.T) {
				w, log := openScenario(t, i18n.English, dark, scenario.page)
				driver, err := app.NewDriver(w.config(), nil)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(driver.Close)
				settle(t, w.model)
				if scenario.setUp != nil {
					scenario.setUp(w.model)
					settle(t, w.model)
				}
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				if len(log.failures) != 0 {
					t.Fatalf("calls failed: %v", log.failures)
				}
			})
		}
	}
}

// The first empty rolling bucket still has a hit target and a localized tooltip.
func TestRollingHourBarHover(t *testing.T) {
	w, _ := openScenario(t, i18n.English, false, PageUsage)
	driver, err := app.NewDriver(w.config(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	settle(t, w.model)
	w.model.opts.Now = func() time.Time { return testNow.Add(30 * time.Minute) }
	w.model.setPeriod(period24h)
	settle(t, w.model)
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	const want = "2026-11-28 15:30 – 2026-11-28 16:30 · Tokens: 0 · Calls: 0"
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label != want {
			continue
		}
		if err := driver.Move(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/2); err != nil {
			t.Fatal(err)
		}
		if err := driver.Advance(time.Second); err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, label := range driver.Snapshot().Labels {
			if label.Layer == ui.TooltipLayer {
				lines = append(lines, label.Value)
			}
		}
		if got := strings.Join(strings.Fields(strings.Join(lines, " ")), " "); got != want {
			t.Fatalf("hover tooltip = %q, want %q", got, want)
		}
		return
	}
	t.Fatal("no hit target for the first rolling hour")
}
