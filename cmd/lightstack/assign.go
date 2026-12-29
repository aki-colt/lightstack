package main

import (
	"crypto/rand"
	"strconv"
	"strings"

	"github.com/aki-colt/lightstack/internal/wire"
)

func root(v string) string {
	if v == "-" {
		return ""
	}
	return v
}
func (q *request) assign(n [6]int64) error {
	c := &q.cmd
	var a [6]string
	copy(a[:], q.args)
	switch q.name {
	case "library.info":
		c.Op = "metadata"
		c.Item = a[0]
	case "library.page":
		c.Op = "page"
		c.Item = a[0]
		c.Position = n[1]
	case "metadata.set":
		var v struct {
			Title, Author, Tags, Alias, Summary string
			Year                                int
		}
		if !strict(a[2], &v) || v.Title == "" {
			return usage
		}
		c.Item = a[0]
		c.Revision = a[1]
		c.Upload = wire.Upload{Title: v.Title, Author: v.Author, Tags: v.Tags, Alias: v.Alias, Summary: v.Summary, Year: v.Year}
	case "collections.add":
		c.Op = "add"
		c.CollectionID = a[0]
		c.Item = a[1]
	case "collections.create", "collections.rename", "collections.link", "collections.move", "collections.unlink", "collections.delete", "collections.remove", "collections.move-item":
		c.Op = "collections.edit"
		e := &c.Collection
		e.Action = strings.TrimPrefix(q.name, "collections.")
		e.ID = a[0]
		e.Revision = q.args[len(q.args)-1]
		switch e.Action {
		case "create":
			e.ID = ""
			e.Name = a[0]
			e.Parent = root(a[1])
			e.Revision = ""
		case "rename":
			e.Name = a[1]
		case "link", "unlink":
			e.Parent = root(a[1])
		case "move":
			e.Parent = root(a[1])
			e.Destination = root(a[2])
		case "remove", "move-item":
			e.ID = ""
			e.Edge = a[0]
			e.Action = "unlinkItem"
			if q.name == "collections.move-item" {
				e.Action = "moveItem"
				e.Destination = a[1]
			}
		}
	case "subtitles.list", "subtitles.select":
		c.Item = a[0]
		c.SubtitleID = a[1]
		if c.Op == "subtitles.select" && a[1] != "auto" && a[1] != "off" && (len(a[1]) != 32 || strings.Trim(a[1], "0123456789abcdef") != "") {
			return usage
		}
	case "progress.set":
		c.Op = "save"
		c.Item = a[0]
		c.Position = n[1]
		c.Seq = 1
	case "bookmarks.list":
		c.Op = "bookmarks"
		c.Item = a[0]
	case "bookmarks.add":
		c.Op = "bookmark.put"
		c.Item = a[0]
		c.Operation = rand.Text()
		c.Bookmark = wire.Bookmark{Name: a[2], Description: a[3], Position: n[1]}
	case "bookmarks.edit", "bookmarks.delete", "bookmarks.resolve":
		c.Item = a[0]
		c.Bookmark.ID = a[1]
		rev, err := positive(a[2])
		if err != nil {
			return err
		}
		c.Bookmark.Revision = rev
		switch q.name {
		case "bookmarks.edit":
			c.Op = "bookmark.put"
			c.Bookmark.Name = a[3]
			c.Bookmark.Description = a[4]
		case "bookmarks.delete":
			c.Op = "bookmark.delete"
		case "bookmarks.resolve":
			c.Op = "bookmark.resolve"
			c.Target = a[3]
		}
	case "scan.list":
		c.Op = "folders.list"
		c.FolderPath = a[0]
	case "scan.run":
		c.Op = "folders.scan"
	case "scan.mkdir":
		c.Op = "folders.mkdir"
		c.FolderPath = a[0]
		c.Folder = a[1]
		c.Revision = a[2]
	case "scan.set":
		c.Op = "folders.set"
		c.Revision = a[0]
		if !strict(a[1], &c.Roots) || c.Roots == nil {
			return usage
		}
		for _, r := range c.Roots {
			if !pathOK(r.Path) {
				return usage
			}
		}
	case "disk.list", "disk.mkdir", "disk.move":
		c.FolderPath = a[0]
		c.Folder = a[1]
		c.Stamp = a[2]
		c.To = a[3]
	case "family.invite", "family.remove":
		c.Target = a[0]
	case "family.accept", "family.cancel", "family.decline":
		c.Invitation = a[0]
	case "settings.set":
		if a[0] != "true" && a[0] != "false" {
			return usage
		}
		c.Op = "preferences"
		c.Enabled = a[0] == "true"
		c.Sort = a[1]
	case "sources.set", "sources.search":
		if a[0] != "-" {
			c.Sources = strings.Split(a[0], ",")
		}
		c.Page = int(n[1])
		c.Query = a[2]
	case "sources.save":
		c.Op = "sources.favorite"
		c.Sources = []string{a[0]}
		c.Page = int(n[1])
		c.Query = a[2]
		c.HitIndex = int(n[3])
		c.Item = a[4]
		c.CollectionID = a[5]
	case "downloads.cancel", "downloads.clear", "downloads.retry":
		c.Item = a[0]
	case "downloads.add":
		c.Sources = []string{"artic"}
		c.Page = int(n[0])
		c.Query = a[1]
		c.HitIndex = int(n[2])
		c.ImageID = a[3]
		c.Destination = a[4]
		c.Operation = rand.Text()
	}
	return nil
}
func positive(v string) (int64, error) {
	n, e := strconv.ParseInt(v, 10, 64)
	if e != nil || n < 1 {
		return 0, usage
	}
	return n, nil
}
