package engine

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/feeds"
	"github.com/petarov/nenu/config"
)

var (
	errNoPublishedPosts = errors.New("feed has no published posts")
)

// SpewAtom generate Atom feed from posts
func SpewAtom(posts []*Post) error {
	feed := &feeds.Feed{
		Title:       config.YMLConfig.Site.Title,
		Link:        &feeds.Link{Href: config.YMLConfig.Site.URL},
		Description: config.YMLConfig.Site.Description,
		Author:      &feeds.Author{Name: config.YMLConfig.Site.Author, Email: ""},
		Copyright:   config.YMLConfig.Footer.Copyright,
	}

	latestDate := time.Time{}

	for _, p := range posts {
		// only add non-draft posts to the feed
		if p.IsPublish {
			feed.Items = append(feed.Items, &feeds.Item{
				Title: p.Title,
				//Image:       &feeds.Image{Url: p.ImageURL},
				Link:        &feeds.Link{Href: p.PermalinkURL},
				Description: p.Summary,
				Author:      &feeds.Author{Name: config.YMLConfig.Site.Author, Email: ""},
				Created:     p.date.UTC(),
			})

			if p.date.After(latestDate) {
				latestDate = p.date.UTC()
			}
		}
	}
	if len(feed.Items) == 0 {
		return errNoPublishedPosts
	}

	// set feed update to latest post's date
	feed.Updated = latestDate

	atom, err := feed.ToAtom()
	if err != nil {
		return err
	}

	f, err := os.Create(filepath.Join(config.TempPath, "feed-atom.xml"))
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(atom)
	return err
}
