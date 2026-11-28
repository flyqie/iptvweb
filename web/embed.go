package web

import "embed"

//go:embed index.html css/style.css js/app.js js/vendor
var Files embed.FS
