package wikiport

import "regexp"

var pageFile = regexp.MustCompile(`/v1/attachments/([0-9a-fA-F-]{36})`)

// PageBody is the page body, as the wiki stores it, of Markdown that a person or an AI client
// wrote or read back through wikiconv.Markdown: the importer's parser and normalizer, so
// headings, tables, rules, line breaks, task lists and callouts keep their shape. A file a
// page names by its plain path (/v1/attachments/<id>) stays; saving the page checks whose it is.
func PageBody(markdown string) string {
	imp := &importer{
		fs:     newFiles(),
		res:    &Result{refs: map[string]bool{}},
		blocks: map[string]string{},
	}
	for _, m := range pageFile.FindAllStringSubmatch(markdown, -1) {
		imp.res.refs[refIn(m[1])] = true
	}
	root := parseFragment(markdownToHTML(markdown, mdOptions{breaks: true}))
	d := &doc{imp: imp}
	d.normalize(root)
	return sanitize(renderChildren(root))
}
