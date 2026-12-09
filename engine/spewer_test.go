package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/petarov/nenu/config"
)

// Tests in this file change package-level config globals and time.Local,
// so they must not use t.Parallel().

const (
	themePath    = "../themes/blazer"
	testDataPath = "../test-data"
	docsPath     = "../docs"
	docsURL      = "https://petarov.github.io/nenu"
)

type siteConfig struct {
	URL          string
	Timezone     string
	GenerateFeed bool
	ShowFeed     bool
	Copyright    string
	Twitter      string
	ShowBuilder  bool
}

func defaultConfig() siteConfig {
	return siteConfig{
		URL:          "https://my.site.tld",
		Timezone:     "UTC",
		GenerateFeed: true,
		ShowFeed:     true,
	}
}

func (c siteConfig) yaml() string {
	return `site:
    url: "` + c.URL + `"
    title: "Test Site"
    description: ""
    author: "Tester"

content:
    font_link: https://fonts.googleapis.com/css?family=Oxygen:300&display=swap
    font_name: "Oxygen"
    timezone: "` + c.Timezone + `"
    locale: "en_US"
    generate_feed: ` + boolYAML(c.GenerateFeed) + `

footer:
    copyright: '` + c.Copyright + `'
    twitter: "` + c.Twitter + `"
    show_builder: ` + boolYAML(c.ShowBuilder) + `
    show_feed: ` + boolYAML(c.ShowFeed) + `
`
}

func boolYAML(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// build generates the site from postsDir with the given config into a fresh
// output dir and returns that dir.
func build(t *testing.T, postsDir string, cfg siteConfig) string {
	t.Helper()
	return buildInto(t, postsDir, cfg, t.TempDir())
}

// buildInto generates the site into outDir, which may hold a previous build.
func buildInto(t *testing.T, postsDir string, cfg siteConfig, outDir string) string {
	t.Helper()

	cfgFile := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(cfgFile, []byte(cfg.yaml()), 0o644); err != nil {
		t.Fatal(err)
	}

	yml, err := config.ParseYMLConfig(cfgFile)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	loc, err := time.LoadLocation(yml.Content.Timezone)
	if err != nil {
		t.Fatalf("load time zone: %v", err)
	}

	config.YMLConfig = yml
	config.TimeZoneLocation = loc
	config.ThemePath = themePath
	config.PostsPath = postsDir
	// Spew overwrites both paths, so they must be reset on every build.
	config.TempPath = t.TempDir()
	config.OutputPath = outDir

	if err := Spew(); err != nil {
		t.Fatalf("Spew: %v", err)
	}
	return config.OutputPath
}

// useLocalTZ sets the machine time zone for the duration of the test.
func useLocalTZ(t *testing.T, loc *time.Location) {
	t.Helper()
	orig := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = orig })
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writePosts(t *testing.T, posts map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range posts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// generatedPages lists .html and .xml files under root (slash-separated,
// relative), skipping theme assets and the given excluded top-level dirs.
func generatedPages(t *testing.T, root string, exclude ...string) []string {
	t.Helper()
	exclude = append(exclude, "js", "styles")
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if slices.Contains(exclude, rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(rel); ext == ".html" || ext == ".xml" {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

type archiveLink struct{ Href, Title string }

var archiveLinkRe = regexp.MustCompile(`<li>\s*<code>[^<]*</code>\s*<a href="([^"]+)">([^<]*)</a>`)

func archiveLinks(html string) []archiveLink {
	var links []archiveLink
	for _, m := range archiveLinkRe.FindAllStringSubmatch(html, -1) {
		links = append(links, archiveLink{m[1], m[2]})
	}
	return links
}

var footerRe = regexp.MustCompile(`(?s)<footer>.*</footer>`)

func footer(t *testing.T, html string) string {
	t.Helper()
	f := footerRe.FindString(html)
	if f == "" {
		t.Fatal("no <footer> in page")
	}
	return f
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected %s to exist: %v", path, err)
	}
}

func assertNotExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected %s not to exist (err=%v)", path, err)
	}
}

// 1. Folder structure and archive

func TestStructure_TestData(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())

	want := []string{
		"2015/01/30/Lorem.html",
		"2015/02/17/curabitur-orci-turpis.html",
		"2016/02/06/welcome-to-jekyll.html",
		"2017/11/30/a-new-age.html",
		"archive.html",
		"feed-atom.xml",
		"index.html",
	}
	if got := generatedPages(t, out); !slices.Equal(got, want) {
		t.Errorf("generated pages:\n got %v\nwant %v", got, want)
	}

	assertExists(t, filepath.Join(out, "js", "blazer.js"))
	assertExists(t, filepath.Join(out, "styles", "blazer.css"))
	for _, tpl := range templateNames {
		if tpl == "archive.html" {
			continue // generated page with the same name
		}
		assertNotExists(t, filepath.Join(out, tpl))
	}
}

func TestStructure_MatchesDocs(t *testing.T) {
	cfg := defaultConfig()
	cfg.URL = docsURL
	out := build(t, filepath.Join(docsPath, "posts"), cfg)

	want := generatedPages(t, docsPath, "posts")
	if got := generatedPages(t, out); !slices.Equal(got, want) {
		t.Errorf("generated pages differ from docs/:\n got %v\nwant %v", got, want)
	}
}

func TestArchive_MatchesDocs(t *testing.T) {
	cfg := defaultConfig()
	cfg.URL = docsURL
	out := build(t, filepath.Join(docsPath, "posts"), cfg)

	want := archiveLinks(readFile(t, filepath.Join(docsPath, "archive.html")))
	if len(want) == 0 {
		t.Fatal("no links parsed from docs/archive.html")
	}
	if got := archiveLinks(readFile(t, filepath.Join(out, "archive.html"))); !slices.Equal(got, want) {
		t.Errorf("archive links (newest first):\n got %v\nwant %v", got, want)
	}
}

func TestArchive_TestData(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())

	u := "https://my.site.tld/"
	want := []archiveLink{
		{u + "2017/11/30/a-new-age.html", "Кисело мляко"},
		{u + "2016/02/06/welcome-to-jekyll.html", "Suspendisse pellentesque"},
		{u + "2015/02/17/curabitur-orci-turpis.html", "Curabitur Orci Turpis"},
		{u + "2015/01/30/Lorem.html", "Lorem"},
	}
	if got := archiveLinks(readFile(t, filepath.Join(out, "archive.html"))); !slices.Equal(got, want) {
		t.Errorf("archive links (newest first):\n got %v\nwant %v", got, want)
	}
}

// 2. Unpublished posts

func TestUnpublished_Skipped(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())

	assertNotExists(t, filepath.Join(out, "2014"))

	archive := readFile(t, filepath.Join(out, "archive.html"))
	for _, s := range []string{"2014/09/09", "some unpublished title"} {
		if strings.Contains(archive, s) {
			t.Errorf("archive.html contains unpublished post (%q)", s)
		}
	}

	// The newest post is published, so it must be the index page.
	if !strings.Contains(readFile(t, filepath.Join(out, "index.html")), "<h2>Кисело мляко</h2>") {
		t.Error("index.html does not show the newest published post")
	}
}

func TestUnpublished_NotInFeed(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())
	feed := readFile(t, filepath.Join(out, "feed-atom.xml"))
	if strings.Contains(feed, "2014/09/09") {
		t.Error("feed-atom.xml contains the unpublished post")
	}
}

func TestUnpublished_NewestPostStillHasIndex(t *testing.T) {
	posts := writePosts(t, map[string]string{
		"2020-01-01-older.md": "---\ntitle: Older\n---\nolder body\n",
		"2020-01-02-draft.md": "---\ntitle: Draft\npublish: false\n---\ndraft body\n",
	})
	out := build(t, posts, defaultConfig())

	index := readFile(t, filepath.Join(out, "index.html"))
	if !strings.Contains(index, "<h2>Older</h2>") {
		t.Error("index.html should show the newest published post")
	}
}

func TestUnpublished_RebuildRemovesStalePost(t *testing.T) {
	posts := writePosts(t, map[string]string{
		"2020-01-01-a.md": "---\ntitle: A\n---\nbody\n",
		"2020-01-02-b.md": "---\ntitle: B\n---\nbody\n",
		"2020-01-03-c.md": "---\ntitle: C\n---\nbody\n",
	})
	out := build(t, posts, defaultConfig())
	if _, err := os.Stat(filepath.Join(out, "2020", "01", "03", "c.html")); err != nil {
		t.Fatalf("first build: %v", err)
	}

	// Unpublish C and rebuild into the same output dir.
	if err := os.WriteFile(filepath.Join(posts, "2020-01-03-c.md"),
		[]byte("---\ntitle: C\npublish: false\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	buildInto(t, posts, defaultConfig(), out)

	assertNotExists(t, filepath.Join(out, "2020", "01", "03", "c.html"))
	if !strings.Contains(readFile(t, filepath.Join(out, "index.html")), "<h2>B</h2>") {
		t.Error("index.html should show B, the newest published post after rebuild")
	}
}

// 3. Footer properties

func TestFooter_AllEmpty(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())

	for _, page := range []string{"2016/02/06/welcome-to-jekyll.html", "index.html", "archive.html"} {
		f := footer(t, readFile(t, filepath.Join(out, page)))
		for _, s := range []string{"twitter.com", `class="gen"`, "github.com/petarov/nenu", "license"} {
			if strings.Contains(f, s) {
				t.Errorf("%s: footer contains %q although footer props are empty:\n%s", page, s, f)
			}
		}
	}
}

func TestFooter_AllSet(t *testing.T) {
	cfg := defaultConfig()
	cfg.Copyright = `<a rel="license" href="https://example.com/LICENSE">MIT License</a>`
	cfg.Twitter = "nenu_test"
	cfg.ShowBuilder = true
	out := build(t, testDataPath, cfg)

	f := footer(t, readFile(t, filepath.Join(out, "2016/02/06/welcome-to-jekyll.html")))
	for _, s := range []string{
		`href="https://twitter.com/nenu_test"`,
		cfg.Copyright, // rendered as raw HTML
		`class="gen"`,
		"github.com/petarov/nenu",
	} {
		if !strings.Contains(f, s) {
			t.Errorf("footer missing %q:\n%s", s, f)
		}
	}
}

// 4. Feed toggles

func TestFeed_Enabled(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())

	feed := readFile(t, filepath.Join(out, "feed-atom.xml"))
	for _, s := range []string{
		"<title>Test Site</title>",
		"https://my.site.tld/2017/11/30/a-new-age.html",
		"https://my.site.tld/2015/01/30/Lorem.html",
	} {
		if !strings.Contains(feed, s) {
			t.Errorf("feed-atom.xml missing %q", s)
		}
	}
}

func TestFeed_ShownInFooter(t *testing.T) {
	out := build(t, testDataPath, defaultConfig())

	if !strings.Contains(readFile(t, filepath.Join(out, "index.html")), "https://my.site.tld/feed-atom.xml") {
		t.Error("index.html does not link feed-atom.xml although show_feed is enabled")
	}
}

func TestFeed_HiddenInFooter(t *testing.T) {
	cfg := defaultConfig()
	cfg.ShowFeed = false
	out := build(t, testDataPath, cfg)

	assertExists(t, filepath.Join(out, "feed-atom.xml"))
	if strings.Contains(readFile(t, filepath.Join(out, "index.html")), "feed-atom.xml") {
		t.Error("index.html links feed-atom.xml although show_feed is disabled")
	}
}

func TestFeed_Disabled(t *testing.T) {
	cfg := defaultConfig()
	cfg.GenerateFeed = false
	cfg.ShowFeed = false
	out := build(t, testDataPath, cfg)

	assertNotExists(t, filepath.Join(out, "feed-atom.xml"))
	if strings.Contains(readFile(t, filepath.Join(out, "index.html")), "feed-atom.xml") {
		t.Error("index.html links feed-atom.xml although generate_feed is disabled")
	}
}

func TestFeed_ShowWithoutGenerateFails(t *testing.T) {
	cfg := defaultConfig()
	cfg.GenerateFeed = false
	cfgFile := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(cfgFile, []byte(cfg.yaml()), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := config.ParseYMLConfig(cfgFile)
	if err == nil || !strings.Contains(err.Error(), "footer.show_feed") {
		t.Errorf("got error %v, want footer.show_feed error", err)
	}
}

var feedUpdatedRe = regexp.MustCompile(`<updated>([^<]+)</updated>`)

// The feed-level <updated> must reflect the newest post, not the build time,
// so that rebuilding unchanged content yields an identical feed.
func TestFeed_UpdatedIsNewestPost(t *testing.T) {
	useLocalTZ(t, time.UTC)
	posts := writePosts(t, map[string]string{
		"2020-01-01-older.md": "---\ntitle: Older\n---\nbody\n",
		"2020-01-02-newer.md": "---\ntitle: Newer\n---\nbody\n",
	})
	out := build(t, posts, defaultConfig()) // timezone: UTC

	m := feedUpdatedRe.FindStringSubmatch(readFile(t, filepath.Join(out, "feed-atom.xml")))
	if m == nil {
		t.Fatal("feed-atom.xml has no <updated> element")
	}
	if got, want := m[1], "2020-01-02T00:00:00Z"; got != want {
		t.Errorf("feed <updated> = %q, want %q (newest post date)", got, want)
	}
}

// 5. Time zone

var postDateRe = regexp.MustCompile(`<code>([^<]+)</code>\s*<br/>`)

func postDate(t *testing.T, html string) string {
	t.Helper()
	m := postDateRe.FindStringSubmatch(html)
	if m == nil {
		t.Fatal("no post date found in page")
	}
	return m[1]
}

// Baseline: machine and config both UTC, date taken from the file name.
func TestTimezone_FilenameDate(t *testing.T) {
	useLocalTZ(t, time.UTC)
	posts := writePosts(t, map[string]string{
		"2020-01-01-x.md": "---\ntitle: X\n---\nbody\n",
	})
	out := build(t, posts, defaultConfig())

	if got, want := postDate(t, readFile(t, filepath.Join(out, "2020/01/01/x.html"))), "Wednesday, 01 January 2020"; got != want {
		t.Errorf("post date = %q, want %q", got, want)
	}
	archive := readFile(t, filepath.Join(out, "archive.html"))
	if !strings.Contains(archive, "<code>Jan 01, 2020</code>") {
		t.Errorf("archive short date missing, want Jan 01, 2020 in:\n%s", archive)
	}
}

func TestTimezone_IndependentOfMachineTZ(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	useLocalTZ(t, la)
	posts := writePosts(t, map[string]string{
		"2020-01-01-x.md": "---\ntitle: X\n---\nbody\n",
	})
	out := build(t, posts, defaultConfig()) // timezone: UTC

	if got, want := postDate(t, readFile(t, filepath.Join(out, "2020/01/01/x.html"))), "Wednesday, 01 January 2020"; got != want {
		t.Errorf("post date = %q, want %q", got, want)
	}
}

func TestTimezone_FrontMatterDateConverted(t *testing.T) {
	useLocalTZ(t, time.UTC)
	posts := writePosts(t, map[string]string{
		"2020-01-01-x.md": "---\ntitle: X\ndate: 2020-01-01T20:00:00Z\n---\nbody\n",
	})
	cfg := defaultConfig()
	cfg.Timezone = "Asia/Tokyo" // UTC+9, so 20:00Z is the next day
	out := build(t, posts, cfg)

	if got, want := postDate(t, readFile(t, filepath.Join(out, "2020/01/01/x.html"))), "Thursday, 02 January 2020"; got != want {
		t.Errorf("post date = %q, want %q", got, want)
	}
}

// A file name date is a calendar date in the configured zone, so it must not
// shift a day back for zones west of UTC.
func TestTimezone_FilenameDateInConfigZone(t *testing.T) {
	useLocalTZ(t, time.UTC)
	posts := writePosts(t, map[string]string{
		"2020-01-01-x.md": "---\ntitle: X\n---\nbody\n",
	})
	cfg := defaultConfig()
	cfg.Timezone = "America/Los_Angeles"
	out := build(t, posts, cfg)

	if got, want := postDate(t, readFile(t, filepath.Join(out, "2020/01/01/x.html"))), "Wednesday, 01 January 2020"; got != want {
		t.Errorf("post date = %q, want %q", got, want)
	}
	archive := readFile(t, filepath.Join(out, "archive.html"))
	if !strings.Contains(archive, "<code>Jan 01, 2020</code>") {
		t.Errorf("archive short date missing, want Jan 01, 2020 in:\n%s", archive)
	}
}

// Site URL

func TestSiteURL_TrailingSlash(t *testing.T) {
	cfg := defaultConfig()
	cfg.URL = "https://my.site.tld/"
	out := build(t, testDataPath, cfg)

	for _, page := range []string{
		"index.html",
		"archive.html",
		"2016/02/06/welcome-to-jekyll.html",
		"feed-atom.xml",
	} {
		if strings.Contains(readFile(t, filepath.Join(out, page)), "my.site.tld//") {
			t.Errorf("%s contains links with a double slash (my.site.tld//)", page)
		}
	}
}

// Liquid site variables

// buildPost builds a single post 2020-01-01-x.md with the given content and
// site URL and returns the generated post page.
func buildPost(t *testing.T, siteURL, content string) string {
	t.Helper()
	posts := writePosts(t, map[string]string{"2020-01-01-x.md": content})
	cfg := defaultConfig()
	cfg.URL = siteURL
	out := build(t, posts, cfg)
	return readFile(t, filepath.Join(out, "2020", "01", "01", "x.html"))
}

func TestLiquid_SiteURL(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n![a]({{ site.url }}/img/a.png)\n")
	if want := `src="https://my.site.tld/blog/img/a.png"`; !strings.Contains(page, want) {
		t.Errorf("post page missing %s", want)
	}
}

func TestLiquid_SiteBaseURL_Subpath(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n![a]({{ site.baseurl }}/img/a.png)\n")
	if want := `src="/blog/img/a.png"`; !strings.Contains(page, want) {
		t.Errorf("post page missing %s", want)
	}
}

func TestLiquid_SiteBaseURL_Root(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/",
		"---\ntitle: X\n---\n![a]({{ site.baseurl }}/img/a.png)\n")
	if want := `src="/img/a.png"`; !strings.Contains(page, want) {
		t.Errorf("post page missing %s", want)
	}
}

func TestLiquid_Spacing(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n![a]({{site.url}}/a.png) ![b]({{  site.baseurl  }}/b.png)\n")
	for _, want := range []string{
		`src="https://my.site.tld/blog/a.png"`,
		`src="/blog/b.png"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("post page missing %s", want)
		}
	}
}

func TestLiquid_UnsupportedPassThrough(t *testing.T) {
	page := buildPost(t, "https://my.site.tld",
		"---\ntitle: X\n---\nname {{ site.title }} link {% post_url x %}\n")
	for _, want := range []string{"{{ site.title }}", "{% post_url x %}"} {
		if !strings.Contains(page, want) {
			t.Errorf("post page should keep %q literally", want)
		}
	}
}

func TestLiquid_FrontMatterUntouched(t *testing.T) {
	page := buildPost(t, "https://my.site.tld",
		"---\ntitle: About {{ site.url }}\n---\nbody\n")
	if want := "<h2>About {{ site.url }}</h2>"; !strings.Contains(page, want) {
		t.Errorf("post page missing %s", want)
	}
}

func TestLiquid_RelativeURL_Subpath(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n![a]({{ \"/img/a.png\" | relative_url }}) ![b]({{ \"img/b.png\" | relative_url }})\n")
	for _, want := range []string{`src="/blog/img/a.png"`, `src="/blog/img/b.png"`} {
		if !strings.Contains(page, want) {
			t.Errorf("post page missing %s", want)
		}
	}
}

func TestLiquid_RelativeURL_Root(t *testing.T) {
	page := buildPost(t, "https://my.site.tld",
		"---\ntitle: X\n---\n![a]({{ \"/img/a.png\" | relative_url }})\n")
	if want := `src="/img/a.png"`; !strings.Contains(page, want) {
		t.Errorf("post page missing %s", want)
	}
}

func TestLiquid_AbsoluteURL(t *testing.T) {
	for _, tc := range []struct{ siteURL, want string }{
		{"https://my.site.tld/blog", `src="https://my.site.tld/blog/img/a.png"`},
		{"https://my.site.tld", `src="https://my.site.tld/img/a.png"`},
	} {
		page := buildPost(t, tc.siteURL,
			"---\ntitle: X\n---\n![a]({{ \"/img/a.png\" | absolute_url }})\n")
		if !strings.Contains(page, tc.want) {
			t.Errorf("site %s: post page missing %s", tc.siteURL, tc.want)
		}
	}
}

func TestLiquid_URLFilterQuotesAndSpacing(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n![a]({{'/a.png'|relative_url}}) ![b]({{  \"/b.png\"  |  absolute_url  }})\n")
	for _, want := range []string{
		`src="/blog/a.png"`,
		`src="https://my.site.tld/blog/b.png"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("post page missing %s", want)
		}
	}
}

func TestLiquid_URLFilterPassThrough(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n"+
			"![a]({{ \"https://cdn.tld/a.png\" | relative_url }})\n\n"+
			"var {{ page.image | relative_url }} chain {{ \"/c.png\" | relative_url | escape }}\n")
	if want := `src="https://cdn.tld/a.png"`; !strings.Contains(page, want) {
		t.Errorf("absolute URL input should be unchanged, post page missing %s", want)
	}
	for _, want := range []string{"{{ page.image | relative_url }}", "| relative_url | escape }}"} {
		if !strings.Contains(page, want) {
			t.Errorf("post page should keep %q literally", want)
		}
	}
}

func TestLiquid_URLFilterAndSiteVarSameLine(t *testing.T) {
	page := buildPost(t, "https://my.site.tld/blog",
		"---\ntitle: X\n---\n![a]({{ site.baseurl }}/a.png) ![b]({{ \"/b.png\" | relative_url }})\n")
	for _, want := range []string{`src="/blog/a.png"`, `src="/blog/b.png"`} {
		if !strings.Contains(page, want) {
			t.Errorf("post page missing %s", want)
		}
	}
}
