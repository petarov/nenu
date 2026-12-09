package config

import (
	"errors"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

type YML struct {
	Site struct {
		Title       string `yaml:"title"`
		Description string `yaml:"description,omitempty"`
		URL         string `yaml:"url"`
		Author      string `yaml:"author,omitempty"`
		// BaseURL is the path part of URL, e.g. "/blog" or "" (Jekyll's site.baseurl)
		BaseURL string `yaml:"-"`
	}
	Content struct {
		FontLink     string `yaml:"font_link"`
		FontName     string `yaml:"font_name"`
		Timezone     string `yaml:"timezone"`
		Locale       string `yaml:"locale"`
		GenerateFeed bool   `yaml:"generate_feed"`
	}
	Footer struct {
		Copyright     string `yaml:"copyright"`
		CopyrightHTML template.HTML
		Twitter       string `yaml:"twitter"`
		ShowBuilder   bool   `yaml:"show_builder"`
		ShowFeed      bool   `yaml:"show_feed"`
	} `yaml:",omitempty,alias"`
	Locales map[string]string
}

func validate(yml *YML) (err error) {
	if len(yml.Site.Title) == 0 {
		return errors.New("site.title cannot be empty")
	}
	if _, err = url.ParseRequestURI(yml.Site.URL); err != nil {
		return fmt.Errorf("site.url: %w", err)
	}
	if len(yml.Content.Timezone) == 0 {
		return errors.New("content.timezone cannot be empty")
	}
	if _, err = url.ParseRequestURI(yml.Content.FontLink); err != nil {
		return fmt.Errorf("content.font_link: %w", err)
	}
	if yml.Footer.ShowFeed && !yml.Content.GenerateFeed {
		return errors.New("footer.show_feed requires content.generate_feed")
	}
	return nil
}

// ParseYMLConfig parses config.yml
func ParseYMLConfig(filepath string) (*YML, error) {
	fmt.Printf("Parsing config file %s\n", filepath)

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var yml YML

	err = yaml.Unmarshal(data, &yml)
	if err != nil {
		return nil, err
	}

	// templates append "/path", avoid "//"
	yml.Site.URL = strings.TrimRight(yml.Site.URL, "/")

	if err = validate(&yml); err != nil {
		return nil, err
	}

	u, err := url.Parse(yml.Site.URL)
	if err != nil {
		return nil, fmt.Errorf("site.url: %w", err)
	}
	yml.Site.BaseURL = u.EscapedPath()

	yml.Locales = Locales["en_US"]

	if Locales[yml.Content.Locale] != nil {
		yml.Locales = Locales[yml.Content.Locale]
	} else {
		// default
		yml.Locales = Locales["en_US"]
	}

	yml.Footer.CopyrightHTML = template.HTML(yml.Footer.Copyright)

	return &yml, nil
}
