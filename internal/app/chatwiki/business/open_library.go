// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package business

import (
	"chatwiki/internal/app/chatwiki/common"
	"chatwiki/internal/app/chatwiki/define"
	"chatwiki/internal/pkg/lib_web"
	"fmt"
	stdhtml "html"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/88250/lute"
	"github.com/88250/lute/ast"
	"github.com/gin-contrib/sse"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
	"github.com/zhimaAi/go_tools/msql"
	"github.com/zhimaAi/go_tools/tool"
	xnethtml "golang.org/x/net/html"
)

func OpenDoc(c *gin.Context) {
	dodKey := c.Param(`key`)
	info, err := common.GetLibDocInfoByDocKey(dodKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(info) <= 0 || cast.ToInt(info[`delete_time`]) != 0 {
		c.HTML(http.StatusOK, `404.html`, gin.H{})
		return
	}
	previewKey := c.Query(`preview`)
	if cast.ToInt(info[`is_pub`]) != define.IsPub && previewKey == "" {
		c.HTML(http.StatusOK, `404.html`, gin.H{})
		return
	}
	library, err := common.GetLibraryData(cast.ToInt(info[`library_id`]))
	if len(library) <= 0 || err != nil {
		common.FmtError(c, `sys_err`)
		return
	}
	// get preview data
	if previewKey != "" {
		if !common.CheckPreviewOpenDoc(library[`library_key`], previewKey) {
			c.HTML(http.StatusOK, `404.html`, gin.H{})
			return
		}
		info = common.GetLibDocInfoByLibrary(cast.ToInt(info[`id`]), cast.ToInt(info[`library_id`]))
		if len(info) == 0 {
			c.HTML(http.StatusOK, `404.html`, gin.H{})
			return
		}
	} else {
		if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
			if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
				c.HTML(http.StatusOK, `404.html`, gin.H{})
				return
			}
		}
	}
	// get catalog
	catalog, err := common.GetLibDocCateLogByCache(cast.ToInt(info[`library_id`]), previewKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	var (
		docKey = cast.ToString(info[`doc_key`])
	)
	prev, next := common.FindPrevAndNext(catalog, docKey)
	if previewKey != "" {
		draftInfo := common.GetLibDocFieldsByLibrary(cast.ToInt(info[`id`]), cast.ToInt(info[`library_id`]), `is_draft,content,draft_content`)
		if len(draftInfo) > 0 {
			if cast.ToInt(draftInfo[`is_draft`]) == define.IsDraft {
				info[`content`] = draftInfo[`draft_content`]
			}
		}
	}
	htmlStr := luteMdToHTML(info[`content`])
	c.HTML(http.StatusOK, `document.html`, gin.H{
		`is_index`:       cast.ToInt(info[`is_index`]),
		`doc_key`:        docKey,
		`title`:          info[`title`],
		`seo_title`:      info[`seo_title`],
		`seo_desc`:       info[`seo_desc`],
		`seo_keywords`:   info[`seo_keywords`],
		`library_title`:  library[`library_name`],
		`library_key`:    library[`library_key`],
		`library_avatar`: library[`avatar`],
		`statistics_set`: template.HTML(library[`statistics_set`]),
		`body`:           template.HTML(htmlStr),
		`catalog`:        catalog,
		`prev_doc`:       prev,
		`next_doc`:       next,
		`preview_key`:    previewKey,
	})
}

var (
	mdColorReg           = regexp.MustCompile(`!!#([0-9a-fA-F]{6})`)
	mdColorPrefixReg     = regexp.MustCompile(`!!#([0-9a-fA-F]{6}) `)
	mdSizeReg            = regexp.MustCompile(`!(\d+)`)
	mdSizePrefixReg      = regexp.MustCompile(`!(\d+) `)
	styleColorItemReg    = regexp.MustCompile(`^color:\s*#[0-9a-fA-F]{6}$`)
	styleFontSizeItemReg = regexp.MustCompile(`^font-size:\s*\d{1,3}px$`)
	styleLineHeightReg   = regexp.MustCompile(`^line-height:\s*1em$`)
	safeDataImageReg     = regexp.MustCompile(`^data:image/(png|jpeg|jpg|gif|webp);base64,[a-zA-Z0-9+/=]+$`)
)

// Non-void dangerous container tags: skip the entire subtree until the matching closing tag.
var sanitizeSkipSubtreeTags = map[string]struct{}{
	`script`:   {},
	`style`:    {},
	`iframe`:   {},
	`frameset`: {},
	`object`:   {},
	`applet`:   {},
	`noscript`: {},
	`noembed`:  {},
	`noframes`: {},
	`svg`:      {},
	`math`:     {},
	`template`: {},
	`textarea`: {},
	`title`:    {},
	`form`:     {},
}

// Void dangerous tags: drop only the current token and never increment skipDepth.
var sanitizeDropOnlyTags = map[string]struct{}{
	`frame`: {},
	`embed`: {},
	`base`:  {},
	`meta`:  {},
	`link`:  {},
}

var sanitizeAllowedTags = map[string]struct{}{
	`h1`: {}, `h2`: {}, `h3`: {}, `h4`: {}, `h5`: {}, `h6`: {},
	`p`: {}, `div`: {}, `span`: {}, `blockquote`: {}, `pre`: {}, `code`: {},
	`ul`: {}, `ol`: {}, `li`: {}, `dl`: {}, `dt`: {}, `dd`: {},
	`table`: {}, `thead`: {}, `tbody`: {}, `tfoot`: {}, `tr`: {}, `th`: {}, `td`: {},
	`a`: {}, `video`: {}, `audio`: {},
	`strong`: {}, `b`: {}, `em`: {}, `i`: {}, `u`: {}, `s`: {}, `del`: {}, `ins`: {},
	`sub`: {}, `sup`: {}, `mark`: {}, `kbd`: {}, `abbr`: {}, `cite`: {}, `q`: {}, `small`: {},
	`details`: {}, `summary`: {}, `figure`: {}, `figcaption`: {},
}

var sanitizeAllowedVoidTags = map[string]struct{}{
	`br`: {}, `hr`: {}, `img`: {}, `source`: {}, `input`: {},
}

func normalizeURLForCheck(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range strings.TrimSpace(raw) {
		if r <= 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

func isSafeHrefURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	norm := normalizeURLForCheck(trimmed)
	if strings.HasPrefix(norm, `#`) {
		return true
	}
	if strings.HasPrefix(norm, `http://`) || strings.HasPrefix(norm, `https://`) || strings.HasPrefix(norm, `mailto:`) {
		return true
	}
	if strings.HasPrefix(norm, `//`) {
		return false
	}
	if strings.HasPrefix(norm, `/`) || strings.HasPrefix(norm, `./`) || strings.HasPrefix(norm, `../`) {
		return true
	}
	// Allow relative paths without a scheme; reject URLs containing ":" with a non-allowlisted scheme.
	colonIdx := strings.IndexByte(norm, ':')
	if colonIdx == -1 {
		return true
	}
	slashIdx := strings.IndexByte(norm, '/')
	qIdx := strings.IndexByte(norm, '?')
	hIdx := strings.IndexByte(norm, '#')
	firstSep := -1
	for _, idx := range []int{slashIdx, qIdx, hIdx} {
		if idx >= 0 && (firstSep == -1 || idx < firstSep) {
			firstSep = idx
		}
	}
	return firstSep >= 0 && firstSep < colonIdx
}

func isSafeMediaURL(raw string, allowDataImage bool) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	norm := normalizeURLForCheck(trimmed)
	if allowDataImage && safeDataImageReg.MatchString(norm) {
		return true
	}
	if strings.HasPrefix(norm, `http://`) || strings.HasPrefix(norm, `https://`) {
		return true
	}
	if strings.HasPrefix(norm, `//`) {
		return false
	}
	if strings.HasPrefix(norm, `/`) || strings.HasPrefix(norm, `./`) || strings.HasPrefix(norm, `../`) {
		return true
	}
	colonIdx := strings.IndexByte(norm, ':')
	if colonIdx == -1 {
		return true
	}
	slashIdx := strings.IndexByte(norm, '/')
	return slashIdx >= 0 && slashIdx < colonIdx
}

func sanitizeSpanStyle(raw string) string {
	parts := strings.Split(raw, `;`)
	safe := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if styleColorItemReg.MatchString(item) || styleFontSizeItemReg.MatchString(item) || styleLineHeightReg.MatchString(item) {
			safe = append(safe, item)
		}
	}
	return strings.Join(safe, `; `)
}

func isGlobalSafeAttr(key string) bool {
	switch key {
	case `id`, `class`, `title`, `dir`, `lang`, `align`:
		return true
	default:
		return false
	}
}

func filterSanitizedAttrs(tag string, attrs []xnethtml.Attribute) (out []xnethtml.Attribute, keepTag bool) {
	if tag == `input` {
		isCheckbox := false
		checked := false
		for _, attr := range attrs {
			k := strings.ToLower(strings.TrimSpace(attr.Key))
			if k == `type` && strings.ToLower(strings.TrimSpace(attr.Val)) == `checkbox` {
				isCheckbox = true
			}
			if k == `checked` {
				checked = true
			}
		}
		if !isCheckbox {
			return nil, false
		}
		out = []xnethtml.Attribute{
			{Key: `type`, Val: `checkbox`},
			{Key: `disabled`, Val: ``},
		}
		if checked {
			out = append(out, xnethtml.Attribute{Key: `checked`, Val: ``})
		}
		return out, true
	}

	out = make([]xnethtml.Attribute, 0, len(attrs))
	hasTargetBlank := false
	relVal := ``
	for _, attr := range attrs {
		k := strings.ToLower(strings.TrimSpace(attr.Key))
		if k == `` || strings.HasPrefix(k, `on`) {
			continue
		}
		v := attr.Val
		switch {
		case isGlobalSafeAttr(k):
			out = append(out, xnethtml.Attribute{Key: k, Val: v})
		case tag == `span` && k == `style`:
			if safeStyle := sanitizeSpanStyle(v); safeStyle != `` {
				out = append(out, xnethtml.Attribute{Key: `style`, Val: safeStyle})
			}
		case tag == `a` && k == `href`:
			if isSafeHrefURL(v) {
				out = append(out, xnethtml.Attribute{Key: `href`, Val: strings.TrimSpace(v)})
			}
		case tag == `a` && k == `target`:
			tv := strings.ToLower(strings.TrimSpace(v))
			if tv == `_blank` || tv == `_self` {
				out = append(out, xnethtml.Attribute{Key: `target`, Val: tv})
				if tv == `_blank` {
					hasTargetBlank = true
				}
			}
		case tag == `a` && k == `rel`:
			relVal = strings.TrimSpace(v)
		case tag == `img` && k == `src`:
			if isSafeMediaURL(v, true) {
				out = append(out, xnethtml.Attribute{Key: `src`, Val: strings.TrimSpace(v)})
			}
		case tag == `img` && (k == `alt` || k == `width` || k == `height` || k == `loading`):
			out = append(out, xnethtml.Attribute{Key: k, Val: v})
		case (tag == `video` || tag == `audio` || tag == `source`) && k == `src`:
			if isSafeMediaURL(v, false) {
				out = append(out, xnethtml.Attribute{Key: `src`, Val: strings.TrimSpace(v)})
			}
		case (tag == `video` || tag == `audio`) && k == `poster`:
			if isSafeMediaURL(v, true) {
				out = append(out, xnethtml.Attribute{Key: `poster`, Val: strings.TrimSpace(v)})
			}
		case (tag == `video` || tag == `audio` || tag == `source`) && (k == `controls` || k == `preload` || k == `width` || k == `height` || k == `type`):
			out = append(out, xnethtml.Attribute{Key: k, Val: v})
		case (tag == `th` || tag == `td`) && (k == `colspan` || k == `rowspan` || k == `align`):
			out = append(out, xnethtml.Attribute{Key: k, Val: v})
		case tag == `ol` && (k == `start` || k == `type`):
			out = append(out, xnethtml.Attribute{Key: k, Val: v})
		}
	}
	if tag == `a` {
		if hasTargetBlank {
			out = append(out, xnethtml.Attribute{Key: `rel`, Val: `noopener noreferrer`})
		} else if relVal != `` {
			safeRelTokens := make([]string, 0, 3)
			for _, tok := range strings.Fields(strings.ToLower(relVal)) {
				if tok == `noopener` || tok == `noreferrer` || tok == `nofollow` {
					safeRelTokens = append(safeRelTokens, tok)
				}
			}
			if len(safeRelTokens) > 0 {
				out = append(out, xnethtml.Attribute{Key: `rel`, Val: strings.Join(safeRelTokens, ` `)})
			}
		}
	}
	return out, true
}

func sanitizeRenderedHTML(rawHTML string) string {
	var buf strings.Builder
	buf.Grow(len(rawHTML))
	z := xnethtml.NewTokenizer(strings.NewReader(rawHTML))
	skipDepth := 0
	for {
		tt := z.Next()
		if tt == xnethtml.ErrorToken {
			break
		}
		tok := z.Token()
		switch tt {
		case xnethtml.DoctypeToken, xnethtml.CommentToken:
			continue
		case xnethtml.StartTagToken:
			tag := strings.ToLower(tok.Data)
			if _, skip := sanitizeSkipSubtreeTags[tag]; skip {
				skipDepth++
				continue
			}
			if skipDepth > 0 {
				continue
			}
			if _, drop := sanitizeDropOnlyTags[tag]; drop {
				continue
			}
			_, isNormal := sanitizeAllowedTags[tag]
			_, isVoid := sanitizeAllowedVoidTags[tag]
			if !isNormal && !isVoid {
				continue
			}
			safeAttrs, keep := filterSanitizedAttrs(tag, tok.Attr)
			if !keep {
				continue
			}
			buf.WriteByte('<')
			buf.WriteString(tag)
			for _, attr := range safeAttrs {
				buf.WriteByte(' ')
				buf.WriteString(attr.Key)
				buf.WriteString(`="`)
				buf.WriteString(stdhtml.EscapeString(attr.Val))
				buf.WriteByte('"')
			}
			buf.WriteByte('>')
		case xnethtml.SelfClosingTagToken:
			tag := strings.ToLower(tok.Data)
			if _, skip := sanitizeSkipSubtreeTags[tag]; skip {
				continue
			}
			if skipDepth > 0 {
				continue
			}
			if _, drop := sanitizeDropOnlyTags[tag]; drop {
				continue
			}
			_, isVoid := sanitizeAllowedVoidTags[tag]
			_, isNormal := sanitizeAllowedTags[tag]
			if !isVoid && !isNormal {
				continue
			}
			safeAttrs, keep := filterSanitizedAttrs(tag, tok.Attr)
			if !keep {
				continue
			}
			buf.WriteByte('<')
			buf.WriteString(tag)
			for _, attr := range safeAttrs {
				buf.WriteByte(' ')
				buf.WriteString(attr.Key)
				buf.WriteString(`="`)
				buf.WriteString(stdhtml.EscapeString(attr.Val))
				buf.WriteByte('"')
			}
			buf.WriteByte('>')
			if isNormal && !isVoid {
				buf.WriteString(`</`)
				buf.WriteString(tag)
				buf.WriteByte('>')
			}
		case xnethtml.EndTagToken:
			tag := strings.ToLower(tok.Data)
			if _, skip := sanitizeSkipSubtreeTags[tag]; skip {
				if skipDepth > 0 {
					skipDepth--
				}
				continue
			}
			if skipDepth > 0 {
				continue
			}
			if _, allowed := sanitizeAllowedTags[tag]; allowed {
				buf.WriteString(`</`)
				buf.WriteString(tag)
				buf.WriteByte('>')
			}
		case xnethtml.TextToken:
			if skipDepth > 0 {
				continue
			}
			buf.WriteString(stdhtml.EscapeString(tok.Data))
		}
	}
	return buf.String()
}

func luteMdToHTML(markdownText string) string {
	l := lute.New()
	l.SetSanitize(true)
	l.SetHeadingID(true)
	l.SetFootnotes(true)
	l.SetAutoSpace(false)
	l.SetIndentCodeBlock(false)
	l.SetLinkBase("")
	l.SetGFMTaskListItem(true)

	// handle font color styles
	l.Md2HTMLRendererFuncs[ast.NodeText] = func(node *ast.Node, entering bool) (string, ast.WalkStatus) {
		if !entering {
			return "", ast.WalkContinue
		}
		text := node.TokensStr()

		var style []string

		// extract color
		if strings.Contains(text, "!!#") {
			if matches := mdColorReg.FindStringSubmatch(text); len(matches) > 1 {
				style = append(style, fmt.Sprintf("color: #%s", matches[1]))
				text = mdColorPrefixReg.ReplaceAllString(text, "")
			}
		}

		// extract font size
		if strings.Contains(text, "!") {
			if matches := mdSizeReg.FindStringSubmatch(text); len(matches) > 1 {
				size := cast.ToInt(matches[1])
				if size > 0 && size <= 999 {
					style = append(style, fmt.Sprintf("font-size: %dpx", size))
					style = append(style, "line-height: 1em")
					text = mdSizePrefixReg.ReplaceAllString(text, "")
				}
			}
		}

		// clean up trailing markers
		content := text
		if strings.HasSuffix(content, "!!") {
			content = content[:len(content)-2]
		}
		if strings.HasSuffix(content, "!") {
			content = content[:len(content)-1]
		}
		content = strings.TrimSpace(content)

		if len(style) > 0 && content != "" {
			return fmt.Sprintf(`<span style="%s">%s</span>`, strings.Join(style, "; "), stdhtml.EscapeString(content)), ast.WalkContinue
		}

		return stdhtml.EscapeString(text), ast.WalkContinue
	}

	markdownText = processVideoSyntax(markdownText)
	return sanitizeRenderedHTML(l.MarkdownStr("", markdownText))
}

func processVideoSyntax(content string) string {
	lines := strings.Split(content, "\n")
	result := make([]string, 0, len(lines))

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "!video[") {
			content := trimmedLine[7:]
			nameEnd := strings.Index(content, "]")
			if nameEnd != -1 && len(content) > nameEnd+1 {
				name := content[:nameEnd]
				mediaURL := strings.Trim(content[nameEnd+1:], "()")
				if mediaURL != "" && isSafeMediaURL(mediaURL, false) {
					videoTag := fmt.Sprintf(`<video controls="controls" src="%s">%s</video>`, stdhtml.EscapeString(mediaURL), stdhtml.EscapeString(name))
					result = append(result, videoTag)
					continue
				}
			}
		}
		if strings.HasPrefix(trimmedLine, "!audio[") {
			content := trimmedLine[7:]
			nameEnd := strings.Index(content, "]")
			if nameEnd != -1 && len(content) > nameEnd+1 {
				name := content[:nameEnd]
				mediaURL := strings.Trim(content[nameEnd+1:], "()")
				if mediaURL != "" && isSafeMediaURL(mediaURL, false) {
					audioTag := fmt.Sprintf(`<audio controls="controls" src="%s">%s</audio>`, stdhtml.EscapeString(mediaURL), stdhtml.EscapeString(name))
					result = append(result, audioTag)
					continue
				}
			}
		}
		result = append(result, line)
	}

	return strings.Join(result, "\n")
}

func OpenHome(c *gin.Context) {
	key := c.Param(`key`)
	library, err := common.GetLibraryDataByKey(key)
	libraryId := cast.ToInt(library[`id`])
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(library) <= 0 {
		c.HTML(http.StatusOK, `404.html`, gin.H{})
		return
	}

	previewKey := c.Query(`preview`)
	title := library[`library_name`]
	content := library[`library_intro`]
	info := common.GetLibDocIndex(libraryId)
	if len(info) > 0 && previewKey == "" && cast.ToInt(info[`is_pub`]) != define.IsPub {
		info = msql.Params{}
	}
	if len(info) > 0 {
		title = info[`title`]
		content = info[`content`]
	}
	// get preview data
	if previewKey != "" {
		if !common.CheckPreviewOpenDoc(library[`library_key`], previewKey) {
			c.HTML(http.StatusOK, `404.html`, gin.H{})
			return
		}
		if cast.ToInt(info[`is_draft`]) == define.IsDraft {
			content = info[`draft_content`]
		}
	} else {
		if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
			if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
				c.HTML(http.StatusOK, `404.html`, gin.H{})
				return
			}
		}
	}
	// get catalog
	catalog, err := common.GetLibDocCateLogByCache(libraryId, previewKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	// get question guide
	questionGuide := common.GetQuestionGuideList(libraryId)
	c.HTML(http.StatusOK, `home.html`, gin.H{
		`doc_key`:        info[`doc_key`],
		`doc_id`:         info[`id`],
		`title`:          title,
		`seo_title`:      info[`seo_title`],
		`seo_desc`:       info[`seo_desc`],
		`seo_keywords`:   info[`seo_keywords`],
		`library_title`:  library[`library_name`],
		`library_key`:    library[`library_key`],
		`library_avatar`: library[`avatar`],
		`statistics_set`: template.HTML(library[`statistics_set`]),
		`content`:        content,
		`catalog`:        catalog,
		`question_guide`: questionGuide,
		`preview_key`:    previewKey,
	})
}

func OpenSearch(c *gin.Context) {
	typ := c.Param(`type`)
	libraryKey := c.Param(`lib_key`)
	library, err := common.GetLibraryDataByKey(libraryKey)
	libraryId := cast.ToInt(library[`id`])
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(library) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	search, err := url.QueryUnescape(c.Query(`v`))
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `param_invalid`, `search`)
		return
	}
	// private access rights
	if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
		if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
			c.HTML(http.StatusOK, `404.html`, gin.H{})
			return
		}
	}
	if typ == `html` {
		// get catalog
		catalog, err := common.GetLibDocCateLogByCache(libraryId, "")
		if err != nil {
			logs.Error(err.Error())
			common.FmtError(c, `sys_err`)
			return
		}
		c.HTML(http.StatusOK, `search.html`, gin.H{
			`library_title`:  library[`library_name`],
			`library_avatar`: library[`avatar`],
			`statistics_set`: template.HTML(library[`statistics_set`]),
			`library_key`:    library[`library_key`],
			`search`:         search,
			`catalog`:        catalog,
		})
	} else if typ == `query` {
		docInfo, _, _, err := common.LibDocSearch(c.Request.Context(), common.GetLang(c), libraryId, search, library)
		if err != nil {
			common.FmtError(c, `sys_err`)
			return
		}
		common.FmtOk(c, docInfo)
	} else {
		// get catalog
		common.FmtOk(c, nil)
	}
}

func OpenAiSummary(c *gin.Context) {
	libraryKey := c.Param(`lib_key`)
	library, err := common.GetLibraryDataByKey(libraryKey)
	libraryId := cast.ToInt(library[`id`])
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(library) == 0 {
		common.FmtError(c, `no_data`)
		return
	}
	search, err := url.QueryUnescape(c.Query(`v`))
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `param_invalid`, `search`)
		return
	}
	// private access rights
	if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
		if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
			c.HTML(http.StatusOK, `404.html`, gin.H{})
			return
		}
	}
	if cast.ToInt(library[`ai_summary`]) != define.AiSummary {
		common.FmtOk(c, nil)
		return
	}
	var (
		IsClose *bool
		wg      = sync.WaitGroup{}
	)
	chanStream := make(chan sse.Event)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err = common.LibDocAiSummary(c.Request.Context(), common.GetLang(c), libraryId, search, library, chanStream, IsClose)
		if err != nil {
			common.FmtError(c, `sys_err`)
			return
		}
	}()
	go func() {
		defer wg.Done()
		c.Stream(func(_ io.Writer) bool {
			if event, ok := <-chanStream; ok {
				if data, ok := event.Data.(string); ok {
					event.Data = strings.ReplaceAll(data, "\r", ``)
				}
				c.SSEvent(event.Event, event.Data)
				return true
			}
			return false
		})
	}()
	wg.Wait()
}

func OpenBindLibList(c *gin.Context) {
	libraryKey := c.Query(`library_key`)
	library, err := common.GetLibraryDataByKey(libraryKey)
	domain := lib_web.GetRequestDomain(c)
	if err != nil {
		common.FmtError(c, `sys_err`)
		return
	}
	if libraryKey != "" && len(library) == 0 {
		common.FmtOk(c, []msql.Params{})
		return
	}
	if len(library) > 0 {
		if cast.ToInt(library[`type`]) != define.OpenLibraryType {
			common.FmtOk(c, []msql.Params{})
			return
		}
		if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
			previewKey := c.Query(`preview`)
			hasPreview := previewKey != "" && common.CheckPreviewOpenDoc(library[`library_key`], previewKey)
			if !hasPreview && !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
				common.FmtOk(c, []msql.Params{})
				return
			}
		}
		if cast.ToString(library[`share_url`]) == "" {
			publicLibrary := msql.Params{
				`id`:            library[`id`],
				`library_name`:  library[`library_name`],
				`avatar`:        library[`avatar`],
				`access_rights`: library[`access_rights`],
				`share_url`:     library[`share_url`],
				`create_time`:   library[`create_time`],
				`library_key`:   library[`library_key`],
			}
			common.FmtOk(c, []msql.Params{publicLibrary})
			return
		}
		domain = cast.ToString(library[`share_url`])
	}
	result, err := common.GetOpenBindLibList(domain, cast.ToString(define.OpenLibraryType))
	if err != nil {
		common.FmtError(c, `sys_err`)
		return
	}
	common.FmtOk(c, result)
}

func OpenDocApi(c *gin.Context) {
	dodKey := c.Param(`key`)
	info, err := common.GetLibDocInfoByDocKey(dodKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(info) <= 0 || cast.ToInt(info[`delete_time`]) != 0 {
		common.FmtOk(c, gin.H{
			`is_404`: 1,
		})
		return
	}
	previewKey := c.Query(`preview`)
	if cast.ToInt(info[`is_pub`]) != define.IsPub && previewKey == "" {
		common.FmtOk(c, gin.H{
			`is_404`: 1,
		})
		return
	}
	library, err := common.GetLibraryData(cast.ToInt(info[`library_id`]))
	if len(library) <= 0 || err != nil {
		common.FmtError(c, `sys_err`)
		return
	}
	// get preview data
	if previewKey != "" {
		if !common.CheckPreviewOpenDoc(library[`library_key`], previewKey) {
			common.FmtOk(c, gin.H{
				`is_404`: 1,
			})
			return
		}
		info = common.GetLibDocInfoByLibrary(cast.ToInt(info[`id`]), cast.ToInt(info[`library_id`]))
		if len(info) == 0 {
			common.FmtOk(c, gin.H{`is_404`: 1})
			return
		}
	} else {
		if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
			if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
				common.FmtOk(c, gin.H{
					`is_404`: 1,
				})
				return
			}
		}
	}
	// get catalog
	catalog, err := common.GetLibDocCateLogByCache(cast.ToInt(info[`library_id`]), previewKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	var (
		docKey = cast.ToString(info[`doc_key`])
	)
	prev, next := common.FindPrevAndNext(catalog, docKey)

	if prev != nil && prev.IsDir == 1 {
		// loop 10 times to find the first non-directory node
		for i := 0; i < 10; i++ {
			// if the first node is an empty folder
			if prev == nil || prev.DocKey == "" {
				break
			}
			prev, _ = common.FindPrevAndNext(catalog, prev.DocKey)
			if prev != nil && prev.IsDir == 0 {
				break
			}
		}
	}

	if next != nil && next.IsDir == 1 {
		// loop 10 times to find the first non-directory node
		for i := 0; i < 10; i++ {
			// if the last node is an empty folder
			if next == nil || next.DocKey == "" {
				break
			}
			_, next = common.FindPrevAndNext(catalog, next.DocKey)
			if next != nil && next.IsDir == 0 {
				break
			}
		}
	}

	if previewKey != "" {
		draftInfo := common.GetLibDocFieldsByLibrary(cast.ToInt(info[`id`]), cast.ToInt(info[`library_id`]), `is_draft,content,draft_content`)
		if len(draftInfo) > 0 {
			if cast.ToInt(draftInfo[`is_draft`]) == define.IsDraft {
				info[`content`] = draftInfo[`draft_content`]
			}
		}
	}
	common.FmtOk(c, gin.H{
		`is_404`:                  0,
		`is_index`:                cast.ToInt(info[`is_index`]),
		`doc_key`:                 docKey,
		`title`:                   info[`title`],
		`seo_title`:               info[`seo_title`],
		`seo_desc`:                info[`seo_desc`],
		`seo_keywords`:            info[`seo_keywords`],
		`create_time`:             info[`create_time`],
		`update_time`:             info[`update_time`],
		`library_title`:           library[`library_name`],
		`library_key`:             library[`library_key`],
		`library_avatar`:          library[`avatar`],
		`icon_template_config_id`: library[`icon_template_config_id`],
		`statistics_set`:          template.HTML(library[`statistics_set`]),
		`body`:                    template.HTML(luteMdToHTML(info[`content`])),
		`catalog`:                 catalog,
		`prev_doc`:                prev,
		`next_doc`:                next,
		`preview_key`:             previewKey,
	})
}

func OpenHomeApi(c *gin.Context) {
	key := c.Param(`key`)
	library, err := common.GetLibraryDataByKey(key)
	libraryId := cast.ToInt(library[`id`])
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(library) <= 0 {
		common.FmtOk(c, gin.H{
			`is_404`: 1,
		})
		return
	}

	previewKey := c.Query(`preview`)
	title := library[`library_name`]
	content := library[`library_intro`]
	info := common.GetLibDocIndex(libraryId)
	if len(info) > 0 && previewKey == "" && cast.ToInt(info[`is_pub`]) != define.IsPub {
		info = msql.Params{}
	}
	if len(info) > 0 {
		title = info[`title`]
		content = info[`content`]
	}
	// get preview data
	if previewKey != "" {
		if !common.CheckPreviewOpenDoc(library[`library_key`], previewKey) {
			common.FmtOk(c, gin.H{
				`is_404`: 1,
			})
			return
		}
		if cast.ToInt(info[`is_draft`]) == define.IsDraft {
			content = info[`draft_content`]
		}
	} else {
		if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
			if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
				common.FmtOk(c, gin.H{
					`is_404`: 1,
				})
				return
			}
		}
	}
	// get catalog
	catalog, err := common.GetLibDocCateLogByCache(libraryId, previewKey)
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	// get question guide
	questionGuide := common.GetQuestionGuideList(libraryId)

	// set default banner
	bannerImgUrl := cast.ToString(info[`banner_img_url`])
	if len(bannerImgUrl) == 0 {
		bannerImgUrl = define.DefaultLibDocBanner
	}

	// render quick documents
	quickDocContentValue := []msql.Datas{}
	if len(cast.ToString(info[`quick_doc_content`])) > 0 {
		var quickDocArr []msql.Datas // quick document content array
		// extract doc_id from quickDocIdArr and store in quickDocIds
		var quickDocIdArr []msql.Datas
		var quickDocIds []int
		if err := tool.JsonDecode(cast.ToString(info[`quick_doc_content`]), &quickDocIdArr); err != nil {
			logs.Error(err.Error())
			return
		}
		for _, quickDocId := range quickDocIdArr {
			if quickDocId[`doc_id`] != nil {
				quickDocIds = append(quickDocIds, int(cast.ToInt(quickDocId[`doc_id`])))
			}
		}
		for _, quickDocId := range quickDocIds {
			quickDocItem := msql.Datas{}
			quickDocInfo := common.GetLibDocInfoByLibrary(quickDocId, libraryId)
			if len(quickDocInfo) <= 0 {
				continue
			}
			// remove deleted documents here
			if cast.ToInt(quickDocInfo[`delete_time`]) != 0 {
				continue
			}
			if previewKey == "" && cast.ToInt(quickDocInfo[`is_pub`]) != define.IsPub {
				continue
			}

			quickDocItem[`id`] = quickDocInfo[`id`]
			quickDocItem[`pid`] = quickDocInfo[`pid`]
			quickDocItem[`doc_key`] = quickDocInfo[`doc_key`]
			quickDocItem[`is_dir`] = quickDocInfo[`is_dir`]
			quickDocItem[`doc_icon`] = quickDocInfo[`doc_icon`]
			quickDocItem[`is_draft`] = quickDocInfo[`is_draft`]
			quickDocItem[`title`] = quickDocInfo[`title`]
			quickDocItem[`content`] = luteMdToHTML(quickDocInfo[`content`])
			quickDocItem[`create_time`] = quickDocInfo[`create_time`]
			quickDocItem[`update_time`] = quickDocInfo[`update_time`]
			quickDocItem[`children`] = common.GetLibDocCateLog(quickDocId, libraryId, false)
			// finally add to array
			quickDocArr = append(quickDocArr, quickDocItem)
		}
		quickDocContentValue = quickDocArr
	}

	// process quick_doc_content again
	quickDocContent := []msql.Datas{}
	if len(cast.ToString(info[`quick_doc_content`])) > 0 {
		err = tool.JsonDecode(cast.ToString(info[`quick_doc_content`]), &quickDocContent)
		if err != nil {
			logs.Error("json encode quick_doc_content error:%v", quickDocContent)
		}
	}

	common.FmtOk(c, gin.H{
		`is_404`:                  0,
		`doc_key`:                 info[`doc_key`],
		`doc_id`:                  info[`id`],
		`title`:                   title,
		`banner_img_url`:          bannerImgUrl,
		`quick_doc_content`:       quickDocContent,
		`quick_doc_content_value`: quickDocContentValue,
		`seo_title`:               info[`seo_title`],
		`seo_desc`:                info[`seo_desc`],
		`seo_keywords`:            info[`seo_keywords`],
		`library_title`:           library[`library_name`],
		`library_key`:             library[`library_key`],
		`library_avatar`:          library[`avatar`],
		`icon_template_config_id`: library[`icon_template_config_id`],
		`statistics_set`:          template.HTML(library[`statistics_set`]),
		`content`:                 content,
		`catalog`:                 catalog,
		`question_guide`:          questionGuide,
		`preview_key`:             previewKey,
	})
}

func OpenSearchApi(c *gin.Context) {
	libraryKey := c.Param(`lib_key`)
	library, err := common.GetLibraryDataByKey(libraryKey)
	libraryId := cast.ToInt(library[`id`])
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	if len(library) == 0 {
		common.FmtOk(c, gin.H{
			`is_404`: 1,
		})
		return
	}
	search, err := url.QueryUnescape(c.Query(`v`))
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `param_invalid`, `search`)
		return
	}
	// private access rights
	if cast.ToInt(library[`access_rights`]) != define.OpenLibraryAccessRights {
		if !common.CanAccessOpenLibrary(c, library, define.PartnerRightsEdit) {
			common.FmtOk(c, gin.H{
				`is_404`: 1,
			})
			return
		}
	}
	// get catalog
	catalog, err := common.GetLibDocCateLogByCache(libraryId, "")
	if err != nil {
		logs.Error(err.Error())
		common.FmtError(c, `sys_err`)
		return
	}
	common.FmtOk(c, gin.H{
		`is_404`:                  0,
		`library_title`:           library[`library_name`],
		`library_avatar`:          library[`avatar`],
		`statistics_set`:          template.HTML(library[`statistics_set`]),
		`library_key`:             library[`library_key`],
		`icon_template_config_id`: library[`icon_template_config_id`],
		`search`:                  search,
		`catalog`:                 catalog,
	})
}
