package main

import (
	"fmt"
	"html"
	"net/http"
	"strings"
	"text/template"
)

const title = "SSTI Lab — Go text/template"
const cheatsheet = `Probe:   {{.}}  -> renders context object
         {{len "hello"}}  -> 5  (built-in functions)
Limited: Go templates sandbox most dangerous operations by design.
         No direct RCE via template syntax alone.
         Gadgets require custom FuncMap entries exposed by the app.
Context: {{printf "%v" .}}
Range:   {{range $k,$v := .}} {{$k}}={{$v}} {{end}}`

func esc(s string) string {
	return html.EscapeString(s)
}

func page(payload, resultBlock string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html><head><title>%s</title></head><body>
<h1>%s</h1>
<form method="POST" action="/">
  <textarea name="payload" rows="6" cols="80">%s</textarea><br><br>
  <input type="submit" value="Render">
</form>
%s
<hr><h2>Cheatsheet</h2><pre>%s</pre>
</body></html>`, title, title, esc(payload), resultBlock, esc(cheatsheet))
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodGet {
		fmt.Fprint(w, page(`{{.}}`, ""))
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	payload := r.FormValue("payload")
	tmpl, err := template.New("ssti").Parse(payload)
	if err != nil {
		fmt.Fprint(w, page(payload, "<h2>Error</h2><pre>"+esc(err.Error())+"</pre>"))
		return
	}
	var sb strings.Builder
	ctx := map[string]string{"user": "admin", "secret": "hunter2"}
	if err := tmpl.Execute(&sb, ctx); err != nil {
		fmt.Fprint(w, page(payload, "<h2>Error</h2><pre>"+esc(err.Error())+"</pre>"))
		return
	}
	fmt.Fprint(w, page(payload, "<h2>Result</h2><pre>"+esc(sb.String())+"</pre>"))
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
