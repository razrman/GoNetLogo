// Package models embeds the demo NetLogo programs shipped with GoNetLogo.
package models

import "embed"

// FS contains the demo models (fire, life, termites, wolf sheep, output, edge, plot)
// and the Models Library sample Robby the Robot. library/ is the unmodified
// NetLogo Models Library snapshot and gnl/ holds GoNetLogo models. Neither
// tree is embedded; the server and the Open dialog read them from disk.
//
//go:embed *.nlogo
var FS embed.FS
