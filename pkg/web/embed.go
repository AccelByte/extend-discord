// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package web

import (
	"embed"
	"html/template"
	"io/fs"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static/*
var staticFS embed.FS

//go:embed all:dist
var distFS embed.FS

//go:embed all:dist-admin
var distAdminFS embed.FS

// ParseTemplates parses all HTML templates from the embedded filesystem.
func ParseTemplates() (*template.Template, error) {
	return template.ParseFS(templatesFS, "templates/*.html")
}

// Static returns the embedded static files filesystem.
func Static() fs.FS {
	subFS, _ := fs.Sub(staticFS, "static")
	return subFS
}

// ReactApp returns the embedded React app filesystem for SPA serving.
func ReactApp() fs.FS {
	subFS, _ := fs.Sub(distFS, "dist")
	return subFS
}

// AdminApp returns the embedded admin React app filesystem for SPA serving.
func AdminApp() fs.FS {
	subFS, _ := fs.Sub(distAdminFS, "dist-admin")
	return subFS
}
