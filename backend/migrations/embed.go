// Package migrations embute os arquivos SQL para que o binário rode as
// migrations sozinho, sem depender de arquivos no disco.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
