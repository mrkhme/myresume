package server

import (
	"bytes"
	"html"
	"net/url"
)

const downloadLink = `
<style>
#myresume-download {
  all: initial;
  position: fixed;
  right: max(12px, env(safe-area-inset-right));
  bottom: max(12px, env(safe-area-inset-bottom));
  z-index: 9999;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 18px;
  border-radius: 24px;
  background: #164e63;
  color: white;
  font: 600 16px/1.25 system-ui, sans-serif;
  cursor: pointer;
  box-shadow: 0 2px 10px #0003;
}
#myresume-download:hover { background: #083344; }
#myresume-download:focus { outline: 3px solid #0e7490; outline-offset: 3px; box-shadow: 0 0 0 3px white; }
@media print { #myresume-download { display: none !important; } }
</style>
<a id="myresume-download" download href="URL"><svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5"/></svg>Download PDF</a>
`

const versionHeader = "X-Myresume-Version"

const reloadScript = `
<script>
(() => {
  const header = "` + versionHeader + `", version = "VERSION";
  async function check() {
    try {
      const response = await fetch(location.href, {
        method: "HEAD", headers: {[header]: version}, cache: "no-store",
        redirect: "error", referrerPolicy: "no-referrer", mode: "same-origin"
      });
      if (response.status === 404) return;
      const next = response.headers.get(header);
      if (response.ok && next && next !== version && response.headers.get("Content-Type")?.startsWith("text/html")) {
        location.reload();
        return;
      }
    } catch {} // Retry after a temporary network failure.
    setTimeout(check, 1000);
  }
  setTimeout(check, 1000);
})();
</script>
`

func withControls(page []byte, route string, download bool, version string) []byte {
	if !download && version == "" {
		return page
	}
	// Only inspect trailing tags so scripts and comments stay intact.
	end := bytes.TrimRight(page, " \t\r\n\f")
	for _, tag := range []string{"</html>", "</body>"} {
		if i := len(end) - len(tag); i >= 0 && bytes.EqualFold(end[i:], []byte(tag)) {
			end = bytes.TrimRight(end[:i], " \t\r\n\f")
		}
	}
	var link, script []byte
	if download {
		href := (&url.URL{Path: DownloadPath(route)}).EscapedPath()
		link = bytes.Replace([]byte(downloadLink), []byte("URL"), []byte(html.EscapeString(href)), 1)
	}
	if version != "" {
		script = bytes.Replace([]byte(reloadScript), []byte("VERSION"), []byte(version), 1)
	}
	// Print can share the original backing array.
	return bytes.Join([][]byte{page[:len(end)], link, script, page[len(end):]}, nil)
}
