package console

import (
	"html/template"
	"net/http"
)

var templates = template.Must(template.New("pages").Parse(`
{{define "layout"}}<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>{{.Title}}</title>
<style>
body{font-family:sans-serif;margin:24px;color:#222}
nav a{margin-right:12px}
table{border-collapse:collapse;margin-top:12px}
td,th{border:1px solid #ccc;padding:6px 10px;font-size:13px}
</style></head><body>
<nav><a href="/">总览</a><a href="/console/docs">文档</a><a href="/console/segments">索引段</a><a href="/console/search">查询</a><a href="/console/audit">审计</a></nav>
<h2>{{.Title}}</h2>{{.Body}}</body></html>{{end}}
{{define "index"}}{{template "layout" .}}{{end}}
{{define "docs"}}{{template "layout" .}}{{end}}
{{define "segments"}}{{template "layout" .}}{{end}}
{{define "search"}}{{template "layout" .}}{{end}}
{{define "audit"}}{{template "layout" .}}{{end}}
`))

type pageData struct {
	Title string
	Body  template.HTML
}

func (a *API) render(w http.ResponseWriter, name, title string, body template.HTML) {
	data := pageData{Title: title, Body: body}
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *API) IndexPage(w http.ResponseWriter, r *http.Request) {
	stats := a.state.Summarize()
	body := template.HTML(`<p>文档 ` + itoa(stats.Documents) + ` 篇（活跃 ` + itoa(stats.ActiveDocs) + `），索引段 ` + itoa(stats.Segments) + ` 个（可见 ` + itoa(stats.VisibleSegs) + `），词项 ` + itoa(stats.Terms) + ` 个。</p>`)
	a.render(w, "index", "总览", body)
}

func (a *API) DocsPage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, d := range a.state.Documents() {
		rows += `<tr><td>` + d.ID + `</td><td>` + d.Title + `</td><td>` + d.Status + `</td><td>v` + itoa(d.Version) + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>ID</th><th>标题</th><th>状态</th><th>版本</th></tr>` + rows + `</table>`)
	a.render(w, "docs", "文档管理", body)
}

func (a *API) SegmentsPage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, s := range a.state.Segments() {
		rows += `<tr><td>` + s.ID + `</td><td>` + s.State + `</td><td>` + boolText(s.Visible) + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>段</th><th>状态</th><th>可见</th></tr>` + rows + `</table>`)
	a.render(w, "segments", "索引段监控", body)
}

func (a *API) SearchPage(w http.ResponseWriter, r *http.Request) {
	body := template.HTML(`<form method="get" action="/api/search"><input name="q" placeholder="关键词"><button>搜索</button></form>`)
	a.render(w, "search", "查询调试", body)
}

func (a *API) AuditPage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, e := range a.state.RecentAudit(50) {
		rows += `<tr><td>` + e.Action + `</td><td>` + e.Target + `</td><td>` + e.Detail + `</td><td>` + e.At.Format("2006-01-02 15:04:05") + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>动作</th><th>对象</th><th>详情</th><th>时间</th></tr>` + rows + `</table>`)
	a.render(w, "audit", "审计日志", body)
}
