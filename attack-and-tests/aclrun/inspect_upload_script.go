package aclrun

import _ "embed"

// Скрипт = internal/proxy/inspect/test/testscripts/upload_file_heuristic.lua (копия в testdata).
//
//go:embed testdata/upload_file_heuristic.lua
var inspectScriptRequestUploadHeuristic string