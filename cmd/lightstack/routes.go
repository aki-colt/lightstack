package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/aki-colt/lightstack/internal/wire"
)

type route struct {
	syntax  string
	confirm bool
}

var routes = []route{
	{"health", false}, {"auth check", false}, {"devices list", false}, {"devices revoke ID", true},
	{"library list", false}, {"library search TEXT", false}, {"library info ITEM", false}, {"library page ITEM INDEX", false},
	{"metadata set ITEM REV JSON", true},
	{"collections list", false}, {"collections create NAME [PARENT]", false}, {"collections add ID ITEM", false},
	{"collections rename ID NAME REV", true}, {"collections delete ID REV", true},
	{"collections move ID PARENT DEST REV", true}, {"collections link ID PARENT REV", false}, {"collections unlink ID PARENT REV", true},
	{"collections remove EDGE REV", true}, {"collections move-item EDGE DEST REV", true},
	{"subtitles list ITEM", false}, {"subtitles select ITEM TRACK", false},
	{"progress get ITEM", false}, {"progress set ITEM POSITION", true},
	{"bookmarks list ITEM", false}, {"bookmarks add ITEM POSITION NAME [DESCRIPTION]", false},
	{"bookmarks edit ITEM ID REV NAME [DESCRIPTION]", true}, {"bookmarks delete ITEM ID REV", true},
	{"bookmarks resolve ITEM ID REV [AUTHOR]", false},
	{"scan list [PATH]", false}, {"scan run", false}, {"scan mkdir PATH NAME REV", true}, {"scan set REV ROOTS_JSON", true},
	{"disk roots", false}, {"disk list PATH", false}, {"disk mkdir PATH NAME", true}, {"disk move PATH NAME STAMP DEST", true},
	{"upload targets", false}, {"upload add FILE DEST [TITLE]", true},
	{"family show", false}, {"family create", true}, {"family invite ACCOUNT", true}, {"family accept INVITE", true}, {"family decline INVITE", true},
	{"family cancel INVITE", true}, {"family leave", true}, {"family remove ACCOUNT", true}, {"family disband", true},
	{"settings show", false}, {"settings set ENABLED SORT", true},
	{"sources list", false}, {"sources set IDS", true}, {"sources search IDS PAGE TEXT", false},
	{"sources save ID PAGE TEXT INDEX URL COLLECTION", true},
	{"downloads list", false}, {"downloads add PAGE TEXT INDEX IMAGE DEST", true}, {"downloads cancel ID", true}, {"downloads clear ID", true}, {"downloads retry ID", true},
}

func help() string {
	var b strings.Builder
	b.WriteString("LightStack client\n  lightstack [--json] [--yes] [--shelf ACCOUNT] MODE COMMAND\n  lightstack --version | --help\n\nRemote: --server URL [--instance ID] --account NAME --password-stdin\n  Pipe one password line. Health only needs --server. HTTPS or loopback.\nOffline: --media DIR --state DB [--scan-tree NAME=DIR] [--upload-to NAME=REL] [--source ID]\n  Close other profile owners first. Never use a server database.\n\nCommands (* requires --yes, REV from latest list/info, '-' for root or empty selection):\n")
	for _, r := range routes {
		mark := " "
		if r.confirm {
			mark = "*"
		}
		fmt.Fprintf(&b, " %s %s\n", mark, r.syntax)
	}
	b.WriteString("Positions are zero-based pages or milliseconds. IDS is comma separated.\nMetadata replaces Title, Author, Alias, Summary, Tags and Year. Scan set replaces the root array.\nExit: 0 OK, 1 failed, 2 usage, 3 login, 4 conflict, 5 connection/profile.\n")
	return b.String()
}

type request struct {
	name string
	args []string
	cmd  wire.Command
}

func parse(args []string, yes bool) (request, error) {
	for _, s := range args {
		if len(s) > 65536 || strings.TrimSpace(s) == "" || !utf8.ValidString(s) || strings.IndexFunc(s, unicode.IsControl) >= 0 {
			return request{}, usage
		}
	}
	for _, r := range routes {
		fields := strings.Fields(r.syntax)
		n := min(2, len(fields))
		if len(args) < n || strings.Join(fields[:n], " ") != strings.Join(args[:n], " ") {
			continue
		}
		if r.confirm && !yes || len(args) > len(fields) || len(args) < len(fields)-1 || len(args) < len(fields) && !strings.HasPrefix(fields[len(fields)-1], "[") {
			return request{}, usage
		}
		q := request{name: strings.Join(args[:n], "."), args: args[n:]}
		return q, q.prepare(fields[n:])
	}
	return request{}, usage
}
func pathOK(p string) bool { return fs.ValidPath(p) && p != "." && !strings.ContainsAny(p, "\\:") }
func strict(raw string, v any) bool {
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	return strings.TrimSpace(raw) != "null" && d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func (q *request) prepare(fields []string) error {
	c := &q.cmd
	c.Op = q.name
	var nums [6]int64
	for i, value := range q.args {
		switch strings.Trim(fields[i], "[]") {
		case "PATH", "DEST":
			if !pathOK(value) {
				return usage
			}
		case "INDEX", "PAGE", "POSITION":
			n, e := strconv.ParseInt(value, 10, 64)
			if e != nil || n < 0 || fields[i] == "PAGE" && n < 1 {
				return usage
			}
			nums[i] = n
		}
	}
	return q.assign(nums)
}
