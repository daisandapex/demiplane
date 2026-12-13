// SPDX-FileCopyrightText: 2026 Dais & Apex
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"strings"
	"testing"
	"time"
)

func TestComputeSeries(t *testing.T) {
	cases := []struct {
		name             string
		slug             string
		siblings         []string
		wantPrev, wantNx string
		wantPos, wantTot int
		wantSeries       bool
	}{
		{"middle", "dispatch-08", []string{"dispatch-07", "dispatch-09"}, "dispatch-07", "dispatch-09", 2, 3, true},
		{"first", "demo-a", []string{"demo-b", "demo-c"}, "", "demo-b", 1, 3, true},
		{"last", "demo-c", []string{"demo-a", "demo-b"}, "demo-b", "", 3, 3, true},
		{"singleton", "solo", nil, "", "", 1, 1, false},
		{"pair", "x-1", []string{"x-2"}, "", "x-2", 1, 2, true},
		{"gap-prev-missing", "l-05", []string{"l-03", "l-09"}, "l-03", "l-09", 2, 3, true},
		{"dupe-and-self-defused", "d-2", []string{"d-1", "d-2", "d-1"}, "d-1", "", 2, 2, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := computeSeries(tc.slug, tc.siblings)
			if n.prev != tc.wantPrev || n.next != tc.wantNx {
				t.Errorf("prev/next = %q/%q, want %q/%q", n.prev, n.next, tc.wantPrev, tc.wantNx)
			}
			if n.pos != tc.wantPos || len(n.members) != tc.wantTot {
				t.Errorf("pos/total = %d/%d, want %d/%d", n.pos, len(n.members), tc.wantPos, tc.wantTot)
			}
			if n.isSeries() != tc.wantSeries {
				t.Errorf("isSeries = %v, want %v", n.isSeries(), tc.wantSeries)
			}
		})
	}
}

// TestColophonSeriesRendering pins the mock's nav row for a mid-series artifact:
// muted previous, position and accented next (no wordmark), with sibling
// links minted against the content base, plus the meta row.
func TestColophonSeriesRendering(t *testing.T) {
	pub := time.Date(2026, 7, 15, 9, 0, 0, 0, time.UTC)
	out := string(Markdown([]byte("# Lesson\n\nBody."), Options{
		Colophon:    true,
		Slug:        "dispatch-08",
		Published:   pub,
		Siblings:    []string{"dispatch-07", "dispatch-09"},
		ContentBase: "https://c.example",
		IndexURL:    "https://demiplane.example/gallery",
	}))
	for _, want := range []string{
		`<div class="colo">`,
		`<a class="prev" href="https://c.example/dispatch-07">`,
		`<span class="pos">2 of 3</span>`,
		`<a class="next" href="https://c.example/dispatch-09">`,
		`<time datetime="2026-07-15" title="Published">2026-07-15</time>`,
		`<a href="https://demiplane.example/gallery">All artifacts`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("colophon missing %q\n%s", want, out)
		}
	}
	// The token colors and colophon styling are wired in.
	if strings.Contains(out, `<span class="mark">`) {
		t.Errorf("the series row must not carry a wordmark:\n%s", out)
	}
	for _, css := range []string{"--tok-key", ".colo .nav a.next", ".colo .meta{"} {
		if !strings.Contains(out, css) {
			t.Errorf("colophon output missing CSS %q", css)
		}
	}
	// p1 (demiplane-10n): the colophon meta links hover with an underline, unifying
	// their affordance with the nav links (which already underline on hover).
	if !strings.Contains(out, ".colo .meta a:hover{color:var(--accent,oklch(0.445 0.122 23));text-decoration:underline") {
		t.Errorf("colophon meta hover should underline to match nav links:\n%s", out)
	}
}

// TestColophonSingletonNoNav verifies a singleton artifact shows the meta row but
// no prev/next nav row (and thus no wordmark, which lives in that row).
func TestColophonSingletonNoNav(t *testing.T) {
	out := string(Markdown([]byte("# Solo"), Options{
		Colophon:  true,
		Slug:      "solo",
		Published: time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC),
		IndexURL:  "https://demiplane.example/gallery",
	}))
	if strings.Contains(out, `class="nav"`) || strings.Contains(out, `class="prev"`) || strings.Contains(out, `class="next"`) {
		t.Errorf("singleton colophon must not render a nav row:\n%s", out)
	}
	if !strings.Contains(out, `<div class="meta">`) || !strings.Contains(out, ">2026-07-15</time>") {
		t.Errorf("singleton colophon must still render the meta row:\n%s", out)
	}
}

// TestColophonOmittedWhenDisabled confirms the colophon is opt-in.
func TestColophonOmittedWhenDisabled(t *testing.T) {
	out := string(Markdown([]byte("# X"), Options{}))
	if strings.Contains(out, `class="colo"`) {
		t.Errorf("colophon emitted without Options.Colophon:\n%s", out)
	}
}

// TestColophonSizeIsReal verifies the size sentinel is resolved to the document's
// own byte length (a human size), never leaked, and self-consistent to the KB.
func TestColophonSizeIsReal(t *testing.T) {
	out := string(Markdown([]byte("# X\n\n"+strings.Repeat("word ", 400)), Options{
		Colophon:  true,
		Slug:      "solo",
		Published: time.Now(),
		IndexURL:  "https://demiplane.example/gallery",
	}))
	if strings.Contains(out, sizeSentinel) {
		t.Errorf("size sentinel leaked into output")
	}
	if !strings.Contains(out, " KB") && !strings.Contains(out, " B") {
		t.Errorf("colophon meta row missing a human size:\n%s", out)
	}
	// The reported size equals the finished document length (fixed-point): the
	// document IS what the store records, so this is the artifact's real size.
	if !strings.Contains(out, humanSize(int64(len(out)))) {
		t.Errorf("colophon size does not match the document byte length (%d → %q)",
			len(out), humanSize(int64(len(out))))
	}
}

// TestColophonOneLineOnPhones: below 40rem the size and its separator drop
// out, so date, the index link and the credit fit one line.
func TestColophonOneLineOnPhones(t *testing.T) {
	out := colophon(Options{Colophon: true, Footer: true, IndexURL: "/gallery", Published: time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)}, seriesNav{})
	if !strings.Contains(out, `<span class="size">`+sizeSentinel+`</span><span>&middot;</span>`) {
		t.Errorf("size should carry its class, followed by its separator:\n%s", out)
	}
	if !strings.Contains(coloCSS, "@media (max-width:40rem){.colo .meta{font-size:.75rem;gap:.1rem .35rem}.colo .meta .size,.colo .meta .size+span{display:none}}") {
		t.Error("phone rule hiding the size is missing")
	}
}

// TestColophonDateIsUTC: the colophon dates the page in UTC, as the byline
// does, so a page published near midnight off UTC shows one date, not two.
func TestColophonDateIsUTC(t *testing.T) {
	east := time.FixedZone("UTC-5", -5*3600)
	out := string(Markdown([]byte("# X\n\nText.\n"), Options{Header: true, Colophon: true, Slug: "solo",
		Published: time.Date(2026, 11, 5, 23, 30, 0, 0, east)}))
	colo := between(t, out, `<div class="meta">`, "</div>")
	if !strings.Contains(colo, `datetime="2026-11-06"`) {
		t.Errorf("colophon should date the page in UTC (2026-11-06):\n%s", colo)
	}
	if !strings.Contains(out, `<time class="tstamp" datetime="2026-11-06">`) {
		t.Errorf("byline should date the page in UTC (2026-11-06):\n%s", out)
	}
}

func TestSeriesNavigationTogether(t *testing.T) {
	for _, tc := range []struct {
		slug                 string
		wantTree, wantFooter bool
		position             string
	}{
		{"part-02", true, true, "2 of 3"},
		{"", false, true, "1 of 4"},
	} {
		siblings := []string{"part-03", "", "part-01", "part-02", "part-01"}
		out := string(Markdown([]byte("# Lesson"), Options{
			Header: true, Colophon: true, Slug: tc.slug, Siblings: siblings,
		}))
		if strings.Contains(out, `id="ftree"`) != tc.wantTree || strings.Contains(out, `class="nav"`) != tc.wantFooter {
			t.Errorf("slug %q: wrong navigation visibility", tc.slug)
		}
		want := 1
		if tc.wantTree {
			want++
		}
		if got := strings.Count(out, `<span class="pos">`+tc.position+`</span>`); got != want {
			t.Errorf("slug %q: position %q appears %d times, want %d", tc.slug, tc.position, got, want)
		}
	}
}
